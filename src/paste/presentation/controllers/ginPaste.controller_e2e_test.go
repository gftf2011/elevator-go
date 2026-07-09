package controllers

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	infraPasteGw "paste-bin-go/src/paste/infra/gateways/paste"
	infraPasteStorage "paste-bin-go/src/paste/infra/gateways/pasteStorage"
	infraPasteRepo "paste-bin-go/src/paste/infra/repositories/paste"
	infraPasteUrlRepo "paste-bin-go/src/paste/infra/repositories/pasteUrl"
	sharedUow "paste-bin-go/src/shared/infra/uow"
	infraUserRepo "paste-bin-go/src/user/infra/repositories/user"
)

const (
	e2eUserID  = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	testBucket = "test-paste-bucket"
	testRegion = "us-east-1"
)

var (
	testDB            *gorm.DB
	testRedis         *redis.Client
	testCacheRedis    *redis.Client
	testS3            *s3.Client
	testRouter        *gin.Engine
	testMinioEndpoint string
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()

	// --- Postgres ---
	pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:18",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_USER":     "test",
				"POSTGRES_PASSWORD": "test",
				"POSTGRES_DB":       "testdb",
			},
			WaitingFor: wait.ForListeningPort("5432/tcp"),
		},
		Started: true,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to start postgres: %v", err))
	}
	defer pgContainer.Terminate(ctx)

	pgHost, _ := pgContainer.Host(ctx)
	pgPort, _ := pgContainer.MappedPort(ctx, "5432")

	testDB, err = gorm.Open(postgres.Open(fmt.Sprintf(
		"host=%s port=%s user=test password=test dbname=testdb sslmode=disable",
		pgHost, pgPort.Port(),
	)), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		panic(fmt.Sprintf("failed to connect to postgres: %v", err))
	}

	for _, migrate := range []func(*gorm.DB) error{
		infraUserRepo.MigrateUserTable,
		infraPasteUrlRepo.MigratePasteUrlTable,
		infraPasteRepo.MigratePasteTable,
	} {
		if err := migrate(testDB); err != nil {
			panic(fmt.Sprintf("migration failed: %v", err))
		}
	}

	// --- Redis ---
	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForListeningPort("6379/tcp"),
		},
		Started: true,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to start redis: %v", err))
	}
	defer redisContainer.Terminate(ctx)

	redisHost, _ := redisContainer.Host(ctx)
	redisPort, _ := redisContainer.MappedPort(ctx, "6379")

	testRedis = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
		DB:   0,
	})
	testCacheRedis = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
		DB:   1,
	})

	// seed paste IDs so the pool can serve them during tests
	ids := make([]any, 20)
	for i := range ids {
		ids[i] = fmt.Sprintf("testCode%02d", i)
	}
	if err := testRedis.RPush(ctx, "paste:ids", ids...).Err(); err != nil {
		panic(fmt.Sprintf("failed to seed redis: %v", err))
	}

	// --- MinIO ---
	minioContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "minio/minio:latest",
			ExposedPorts: []string{"9000/tcp"},
			Env: map[string]string{
				"MINIO_ROOT_USER":     "minioadmin",
				"MINIO_ROOT_PASSWORD": "minioadmin",
			},
			Cmd:        []string{"server", "/data"},
			WaitingFor: wait.ForHTTP("/minio/health/live").WithPort("9000/tcp"),
		},
		Started: true,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to start minio: %v", err))
	}
	defer minioContainer.Terminate(ctx)

	minioHost, _ := minioContainer.Host(ctx)
	minioPort, _ := minioContainer.MappedPort(ctx, "9000")

	testMinioEndpoint = fmt.Sprintf("http://%s:%s", minioHost, minioPort.Port())

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(testRegion),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("minioadmin", "minioadmin", "")),
		awsconfig.WithBaseEndpoint(testMinioEndpoint),
	)
	if err != nil {
		panic(fmt.Sprintf("failed to load aws config: %v", err))
	}

	testS3 = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	if _, err := testS3.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(testBucket),
	}); err != nil {
		panic(fmt.Sprintf("failed to create bucket: %v", err))
	}

	testRouter = buildTestRouter()

	os.Exit(m.Run())
}

func buildTestRouter() *gin.Engine {
	ctrl := NewPasteController(
		sharedUow.NewGormUnitOfWork(testDB, testCacheRedis),
		infraPasteGw.NewRedisPasteGateway(testRedis),
		infraPasteStorage.NewS3PasteStorageGateway(testS3, s3.NewPresignClient(testS3), testBucket, testMinioEndpoint),
	)
	router := gin.New()
	ctrl.RegisterRoutes(router.Group("/api"), injectUserID(e2eUserID), injectUserID(e2eUserID))
	return router
}

// --- helpers ---

func injectUserID(id string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Set("userID", id)
		ctx.Next()
	}
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
}

func doRequestWithHeaders(method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func doRequest(method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var result map[string]any
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	return result
}

func truncateAll(t *testing.T) {
	t.Helper()
	for _, table := range []string{"users", "paste_urls", "pastes"} {
		if err := testDB.Exec(fmt.Sprintf("TRUNCATE TABLE %s", table)).Error; err != nil {
			t.Fatalf("failed to truncate %s: %v", table, err)
		}
	}
	if err := testCacheRedis.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("failed to flush redis cache: %v", err)
	}
}

// seedCompletePaste seeds an S3 object at the final key, a paste_url record pointing
// to it, and a paste record — ready for GetPaste to serve.
func seedCompletePaste(t *testing.T, code string) {
	t.Helper()
	finalKey := fmt.Sprintf("paste/final/%s.txt", code)

	var finalBuf bytes.Buffer
	finalGz := gzip.NewWriter(&finalBuf)
	finalGz.Write([]byte("seeded paste content"))
	finalGz.Close()

	if _, err := testS3.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:          aws.String(testBucket),
		Key:             aws.String(finalKey),
		Body:            bytes.NewReader(finalBuf.Bytes()),
		ContentType:     aws.String("text/plain"),
		ContentEncoding: aws.String("gzip"),
	}); err != nil {
		t.Fatalf("failed to upload final object to minio: %v", err)
	}

	finalUrl := fmt.Sprintf("%s/%s/%s", testMinioEndpoint, testBucket, finalKey)

	if err := infraPasteUrlRepo.NewGormPasteUrlRepository(testDB).Save(pasteRepositories.PasteUrl{
		ID:         uuid.New(),
		Code:       code,
		BucketPath: finalUrl,
		UserID:     e2eUserID,
		CreatedAt:  time.Now(),
	}); err != nil {
		t.Fatalf("failed to seed paste url: %v", err)
	}

	paste, err := pasteDomain.Paste{}.New(code, e2eUserID, nil, nil, pasteDomain.PUBLIC, nil, nil, nil)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}
	if err := infraPasteRepo.NewGormPasteRepository(testDB).Save(paste); err != nil {
		t.Fatalf("failed to seed paste: %v", err)
	}
}

// seedPasteWithExposure seeds only a paste record (no S3 object) with the given
// exposure — used to verify that non-public pastes are excluded from listings.
func seedPasteWithExposure(t *testing.T, code string, exposure pasteDomain.EXPOSURE) {
	t.Helper()
	seedPasteForUser(t, code, e2eUserID, exposure)
}

// seedPasteForUser seeds only a paste record (no S3 object) owned by the given
// user — used to verify per-user listings exclude other users' pastes.
func seedPasteForUser(t *testing.T, code, userID string, exposure pasteDomain.EXPOSURE) {
	t.Helper()

	paste, err := pasteDomain.Paste{}.New(code, userID, nil, nil, exposure, nil, nil, nil)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}
	if err := infraPasteRepo.NewGormPasteRepository(testDB).Save(paste); err != nil {
		t.Fatalf("failed to seed paste: %v", err)
	}
}

// seedExpiredPublicPaste seeds a public paste (no S3 object) whose expiration
// window has already elapsed — used to verify the public listing excludes it.
func seedExpiredPublicPaste(t *testing.T, code string) {
	t.Helper()

	title := "Expired"
	paste, err := pasteDomain.Paste{}.Existing(
		uuid.New(), code, e2eUserID, &title,
		pasteEnums.TEN_MINUTES, pasteDomain.PUBLIC, nil, nil, nil, nil,
		time.Now().Add(-20*time.Minute),
	)
	if err != nil {
		t.Fatalf("failed to build expired paste: %v", err)
	}
	if err := infraPasteRepo.NewGormPasteRepository(testDB).Save(paste); err != nil {
		t.Fatalf("failed to seed expired paste: %v", err)
	}
}

// seedPublicPasteWithTitle seeds a public paste (no S3 object) with the given
// title — used to verify the title search query filters the public listing.
func seedPublicPasteWithTitle(t *testing.T, code, title string) {
	t.Helper()

	paste, err := pasteDomain.Paste{}.New(code, e2eUserID, &title, nil, pasteDomain.PUBLIC, nil, nil, nil)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}
	if err := infraPasteRepo.NewGormPasteRepository(testDB).Save(paste); err != nil {
		t.Fatalf("failed to seed paste: %v", err)
	}
}

// seedPasteUrlWithObject uploads a real object to MinIO and inserts the corresponding
// paste_url record so that CreatePaste can find it and tag it.
func seedPasteUrlWithObject(t *testing.T, code string) {
	t.Helper()
	key := fmt.Sprintf("paste/preseeded_%s.txt", code)

	var seedBuf bytes.Buffer
	seedGz := gzip.NewWriter(&seedBuf)
	seedGz.Write([]byte("hello"))
	seedGz.Close()

	if _, err := testS3.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:          aws.String(testBucket),
		Key:             aws.String(key),
		Body:            bytes.NewReader(seedBuf.Bytes()),
		ContentType:     aws.String("text/plain"),
		ContentEncoding: aws.String("gzip"),
	}); err != nil {
		t.Fatalf("failed to upload object to minio: %v", err)
	}

	objectUrl := fmt.Sprintf("%s/%s/%s", testMinioEndpoint, testBucket, key)

	err := infraPasteUrlRepo.NewGormPasteUrlRepository(testDB).Save(pasteRepositories.PasteUrl{
		ID:         uuid.New(),
		Code:       code,
		BucketPath: objectUrl,
		UserID:     e2eUserID,
		CreatedAt:  time.Now(),
	})
	if err != nil {
		t.Fatalf("failed to seed paste url: %v", err)
	}
}

// --- GetPastes ---

func TestGetPastes_WhenNoPastesExist_ThenShouldReturn200WithEmptyList(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	w := doRequest(http.MethodGet, "/api/v1/paste", nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 0 {
		t.Errorf("expected empty list, got %d items", len(pastes))
	}
	if result["totalItems"] != float64(0) {
		t.Errorf("expected totalItems 0, got %v", result["totalItems"])
	}
}

func TestGetPastes_WhenPublicPastesExist_ThenShouldReturn200WithList(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedCompletePaste(t, "aB3x9Z2q")

	w := doRequest(http.MethodGet, "/api/v1/paste", nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 2 {
		t.Fatalf("expected 2 pastes, got %d", len(pastes))
	}
	if result["page"] != float64(1) {
		t.Errorf("expected page 1, got %v", result["page"])
	}
	if result["totalItems"] != float64(2) {
		t.Errorf("expected totalItems 2, got %v", result["totalItems"])
	}
	if result["totalPages"] != float64(1) {
		t.Errorf("expected totalPages 1, got %v", result["totalPages"])
	}
}

func TestGetPastes_WhenCalledWithoutAuthentication_ThenShouldReturn200(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")

	w := doRequest(http.MethodGet, "/api/v1/paste", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected public endpoint to return %d without auth, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
}

func TestGetPastes_WhenPrivateOrUnlistedPastesExist_ThenShouldExcludeThem(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedPasteWithExposure(t, "aB3x9Z2q", pasteDomain.PRIVATE)
	seedPasteWithExposure(t, "aB3x9Z3q", pasteDomain.UNLISTED)

	w := doRequest(http.MethodGet, "/api/v1/paste", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 1 {
		t.Fatalf("expected 1 public paste, got %d", len(pastes))
	}
	if result["totalItems"] != float64(1) {
		t.Errorf("expected totalItems 1, got %v", result["totalItems"])
	}
}

func TestGetPastes_WhenPageSizeSmallerThanTotal_ThenShouldReturnRequestedPage(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedCompletePaste(t, "aB3x9Z2q")
	seedCompletePaste(t, "aB3x9Z3q")

	w := doRequest(http.MethodGet, "/api/v1/paste?page=2&pageSize=2", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 1 {
		t.Fatalf("expected 1 paste on page 2, got %d", len(pastes))
	}
	if result["page"] != float64(2) {
		t.Errorf("expected page 2, got %v", result["page"])
	}
	if result["pageSize"] != float64(2) {
		t.Errorf("expected pageSize 2, got %v", result["pageSize"])
	}
	if result["totalItems"] != float64(3) {
		t.Errorf("expected totalItems 3, got %v", result["totalItems"])
	}
	if result["totalPages"] != float64(2) {
		t.Errorf("expected totalPages 2, got %v", result["totalPages"])
	}
}

func TestGetPastes_WhenPasteHasExpired_ThenShouldExcludeItFromListing(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedExpiredPublicPaste(t, "aB3x9Z2q")

	w := doRequest(http.MethodGet, "/api/v1/paste", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 1 {
		t.Fatalf("expected 1 non-expired paste, got %d", len(pastes))
	}
	if result["totalItems"] != float64(1) {
		t.Errorf("expected totalItems 1, got %v", result["totalItems"])
	}
}

func TestGetPastes_WhenSearchMatchesTitle_ThenShouldReturnOnlyMatchingPastes(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPublicPasteWithTitle(t, "aB3x9Z1q", "Golang Snippet")
	seedPublicPasteWithTitle(t, "aB3x9Z2q", "Python Snippet")

	w := doRequest(http.MethodGet, "/api/v1/paste?search=golang", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 1 {
		t.Fatalf("expected 1 matching paste, got %d", len(pastes))
	}
	if result["totalItems"] != float64(1) {
		t.Errorf("expected totalItems 1, got %v", result["totalItems"])
	}
}

func TestGetPastes_WhenSearchMatchesNoTitle_ThenShouldReturnEmptyList(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPublicPasteWithTitle(t, "aB3x9Z1q", "Golang Snippet")

	w := doRequest(http.MethodGet, "/api/v1/paste?search=nonexistent", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 0 {
		t.Fatalf("expected 0 matching pastes, got %d", len(pastes))
	}
}

func TestGetPastes_WhenSearchOmitted_ThenShouldReturnAllPastes(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPublicPasteWithTitle(t, "aB3x9Z1q", "Golang Snippet")
	seedPublicPasteWithTitle(t, "aB3x9Z2q", "Python Snippet")

	w := doRequest(http.MethodGet, "/api/v1/paste", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 2 {
		t.Fatalf("expected 2 pastes, got %d", len(pastes))
	}
}

// --- GetUserPastes (me) ---

func TestGetUserPastesMe_WhenUserHasNoPastes_ThenShouldReturn200WithEmptyList(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	w := doRequest(http.MethodGet, "/api/v1/paste/me", nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 0 {
		t.Errorf("expected empty list, got %d items", len(pastes))
	}
	if result["totalItems"] != float64(0) {
		t.Errorf("expected totalItems 0, got %v", result["totalItems"])
	}
}

func TestGetUserPastesMe_WhenUserHasPastes_ThenShouldReturn200WithList(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedCompletePaste(t, "aB3x9Z2q")

	w := doRequest(http.MethodGet, "/api/v1/paste/me", nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 2 {
		t.Fatalf("expected 2 pastes, got %d", len(pastes))
	}
	if result["page"] != float64(1) {
		t.Errorf("expected page 1, got %v", result["page"])
	}
	if result["totalItems"] != float64(2) {
		t.Errorf("expected totalItems 2, got %v", result["totalItems"])
	}
	if result["totalPages"] != float64(1) {
		t.Errorf("expected totalPages 1, got %v", result["totalPages"])
	}
}

func TestGetUserPastesMe_WhenPastesBelongToOtherUsers_ThenShouldExcludeThem(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedPasteForUser(t, "aB3x9Z2q", "b2c3d4e5-f6a7-8901-bcde-f12345678901", pasteDomain.PUBLIC)

	w := doRequest(http.MethodGet, "/api/v1/paste/me", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 1 {
		t.Fatalf("expected 1 paste for authenticated user, got %d", len(pastes))
	}
	if result["totalItems"] != float64(1) {
		t.Errorf("expected totalItems 1, got %v", result["totalItems"])
	}
}

func TestGetUserPastesMe_WhenUserHasPrivateAndUnlistedPastes_ThenShouldIncludeThem(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPasteWithExposure(t, "aB3x9Z1q", pasteDomain.PRIVATE)
	seedPasteWithExposure(t, "aB3x9Z2q", pasteDomain.UNLISTED)

	w := doRequest(http.MethodGet, "/api/v1/paste/me", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 2 {
		t.Fatalf("expected 2 pastes owned by the user regardless of exposure, got %d", len(pastes))
	}
}

func TestGetUserPastesMe_WhenPageSizeSmallerThanTotal_ThenShouldReturnRequestedPage(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")
	seedCompletePaste(t, "aB3x9Z2q")
	seedCompletePaste(t, "aB3x9Z3q")

	w := doRequest(http.MethodGet, "/api/v1/paste/me?page=2&pageSize=2", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	result := decodeBody(t, w)
	pastes, _ := result["pastes"].([]any)
	if len(pastes) != 1 {
		t.Fatalf("expected 1 paste on page 2, got %d", len(pastes))
	}
	if result["page"] != float64(2) {
		t.Errorf("expected page 2, got %v", result["page"])
	}
	if result["pageSize"] != float64(2) {
		t.Errorf("expected pageSize 2, got %v", result["pageSize"])
	}
	if result["totalItems"] != float64(3) {
		t.Errorf("expected totalItems 3, got %v", result["totalItems"])
	}
	if result["totalPages"] != float64(2) {
		t.Errorf("expected totalPages 2, got %v", result["totalPages"])
	}
}

// --- CreateSignedUploadUrl ---

func TestCreateSignedUploadUrl_WhenBodyIsMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	w := doRequest(http.MethodPost, "/api/v1/paste/create/upload-url", nil)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateSignedUploadUrl_WhenExpirationSecondsIsZero_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	w := doRequest(http.MethodPost, "/api/v1/paste/create/upload-url", map[string]any{
		"expiration_seconds": 0,
	})

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateSignedUploadUrl_WhenSuccessful_ThenShouldReturn201WithCodeAndSignedUrl(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	w := doRequest(http.MethodPost, "/api/v1/paste/create/upload-url", map[string]any{
		"expiration_seconds": 900,
	})

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
	body := decodeBody(t, w)
	if body["code"] == "" || body["code"] == nil {
		t.Error("expected non-empty code in response")
	}
	if body["upload_url"] == "" || body["upload_url"] == nil {
		t.Error("expected non-empty upload_url in response")
	}
	fields, ok := body["upload_fields"].(map[string]any)
	if !ok || len(fields) == 0 {
		t.Error("expected non-empty upload_fields in response")
	}
	if fields["policy"] == "" || fields["policy"] == nil {
		t.Error("expected policy in upload_fields")
	}
	if fields["key"] == "" || fields["key"] == nil {
		t.Error("expected key in upload_fields")
	}
}

// --- CreatePaste ---

func TestCreatePaste_WhenBodyIsMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	w := doRequest(http.MethodPost, "/api/v1/paste/create", nil)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreatePaste_WhenCodeIsMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	w := doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"exposure": pasteDomain.PUBLIC,
	})

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreatePaste_WhenPasteUrlNotFound_ThenShouldReturn404(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	w := doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"code": "nonexistent",
	})

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
	body := decodeBody(t, w)
	if body["error"] != "paste url not found" {
		t.Errorf("expected error %q, got %v", "paste url not found", body["error"])
	}
}

func TestCreatePaste_WhenTitleIsInvalid_ThenShouldReturn422(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPasteUrlWithObject(t, "aB3x9Z1q")

	w := doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"code":  "aB3x9Z1q",
		"title": "",
	})

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, w.Code)
	}
}

func TestCreatePaste_WhenSuccessfulWithMinimalParams_ThenShouldReturn201(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPasteUrlWithObject(t, "aB3x9Z1q")

	w := doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"code":            "aB3x9Z1q",
		"expiration_type": pasteEnums.NEVER,
		"exposure":        pasteDomain.PUBLIC,
	})

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
	body := decodeBody(t, w)
	if body["Code"] != "aB3x9Z1q" {
		t.Errorf("expected Code %q, got %v", "aB3x9Z1q", body["Code"])
	}
	if body["UserId"] != e2eUserID {
		t.Errorf("expected UserId %q, got %v", e2eUserID, body["UserId"])
	}
	if body["Title"] != "UNTITLED" {
		t.Errorf("expected default Title %q, got %v", "UNTITLED", body["Title"])
	}
	if body["Folder"] != nil {
		t.Errorf("expected Folder nil, got %v", body["Folder"])
	}
	if body["Password"] != nil {
		t.Errorf("expected Password nil, got %v", body["Password"])
	}
	if body["Tags"] != nil {
		t.Errorf("expected Tags nil, got %v", body["Tags"])
	}
}

func TestCreatePaste_WhenSuccessfulWithFullParams_ThenShouldReturn201(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPasteUrlWithObject(t, "aB3x9Z1q")

	w := doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"code":            "aB3x9Z1q",
		"title":           "My Paste",
		"expiration_type": pasteEnums.ONE_DAY,
		"exposure":        pasteDomain.PRIVATE,
		"folder":          "my-folder",
		"password":        "Secret@123",
		"tags":            []string{"go", "test"},
	})

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
	body := decodeBody(t, w)
	if body["Code"] != "aB3x9Z1q" {
		t.Errorf("expected Code %q, got %v", "aB3x9Z1q", body["Code"])
	}
	if body["Title"] != "My Paste" {
		t.Errorf("expected Title %q, got %v", "My Paste", body["Title"])
	}
	if body["Folder"] != "my-folder" {
		t.Errorf("expected Folder %q, got %v", "my-folder", body["Folder"])
	}
	if _, ok := body["Password"]; ok {
		t.Error("expected Password to be absent from response, but it was present")
	}
	if _, ok := body["Salt"]; ok {
		t.Error("expected Salt to be absent from response, but it was present")
	}
	tags, ok := body["Tags"].([]any)
	if !ok || len(tags) != 2 {
		t.Errorf("expected 2 tags, got %v", body["Tags"])
	}
}

// --- GetPaste ---

func TestGetPaste_WhenPasteNotFound_ThenShouldReturn404(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	w := doRequest(http.MethodGet, "/api/v1/paste/notExist", nil)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestGetPaste_WhenSuccessful_ThenShouldReturnPasteAndDownloadUrl(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedCompletePaste(t, "aB3x9Z1q")

	w := doRequest(http.MethodGet, "/api/v1/paste/aB3x9Z1q", nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	body := decodeBody(t, w)

	paste, ok := body["paste"].(map[string]any)
	if !ok {
		t.Fatalf("expected paste object in response, got %T", body["paste"])
	}
	if paste["Code"] != "aB3x9Z1q" {
		t.Errorf("expected Code %q, got %v", "aB3x9Z1q", paste["Code"])
	}

	downloadUrl, ok := body["download_url"].(string)
	if !ok || downloadUrl == "" {
		t.Fatalf("expected non-empty download_url in response")
	}

	resp, err := http.Get(downloadUrl)
	if err != nil {
		t.Fatalf("failed to fetch download URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 from download URL, got %d", resp.StatusCode)
	}
	content, _ := io.ReadAll(resp.Body)
	if string(content) != "seeded paste content" {
		t.Errorf("expected content %q, got %q", "seeded paste content", string(content))
	}
}

func TestGetPaste_WhenPasswordRequired_ThenNoPasswordShouldReturn401(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	// create paste with password via the API flow
	seedPasteUrlWithObject(t, "aB3x9Z1q")
	doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"code":     "aB3x9Z1q",
		"exposure": pasteDomain.PUBLIC,
		"password": "Secret@123",
	})

	w := doRequest(http.MethodGet, "/api/v1/paste/aB3x9Z1q", nil)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestGetPaste_WhenPasswordRequired_ThenCorrectPasswordShouldReturn200(t *testing.T) {
	skipIfShort(t)
	truncateAll(t)

	seedPasteUrlWithObject(t, "aB3x9Z1q")
	doRequest(http.MethodPost, "/api/v1/paste/create", map[string]any{
		"code":     "aB3x9Z1q",
		"exposure": pasteDomain.PUBLIC,
		"password": "Secret@123",
	})

	w := doRequestWithHeaders(http.MethodGet, "/api/v1/paste/aB3x9Z1q", nil, map[string]string{
		"X-Paste-Password": "Secret@123",
	})

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
}
