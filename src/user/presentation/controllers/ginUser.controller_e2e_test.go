package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	sharedUow "paste-bin-go/src/shared/infra/uow"
	infraTokenGateway "paste-bin-go/src/user/infra/gateways/token"
	infraPasteRepo "paste-bin-go/src/paste/infra/repositories/paste"
	infraPasteUrlRepo "paste-bin-go/src/paste/infra/repositories/pasteUrl"
	infraUserRepo "paste-bin-go/src/user/infra/repositories/user"
)

const (
	testJWTSecret   = "test-secret-key"
	testJWTIssuer   = "test-issuer"
	testJWTAudience = "test-audience"
)

var (
	testDB     *gorm.DB
	testRouter *gin.Engine
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()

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

	testRouter = buildTestRouter()

	os.Exit(m.Run())
}

func buildTestRouter() *gin.Engine {
	uow := sharedUow.NewGormUnitOfWork(testDB, nil)
	tokenGateway := infraTokenGateway.NewJWTGateway(testJWTSecret, 24*time.Hour, testJWTIssuer, testJWTAudience)

	ctrl := NewUserController(uow, tokenGateway)
	router := gin.New()
	ctrl.RegisterRoutes(router.Group("/api"))
	return router
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping e2e test")
	}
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

func truncateUsers(t *testing.T) {
	t.Helper()
	if err := testDB.Exec("TRUNCATE TABLE users").Error; err != nil {
		t.Fatalf("failed to truncate users: %v", err)
	}
}

func signUpUser(t *testing.T, nickname, email, password string) map[string]any {
	t.Helper()
	w := doRequest(http.MethodPost, "/api/v1/sign-up", map[string]any{
		"nickname": nickname,
		"email":    email,
		"password": password,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("failed to seed user via sign-up: status %d, body %s", w.Code, w.Body.String())
	}
	return decodeBody(t, w)
}

// --- SignUp ---

func TestSignUp_WhenBodyIsMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	w := doRequest(http.MethodPost, "/api/v1/sign-up", nil)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestSignUp_WhenRequiredFieldsAreMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	cases := []struct {
		name string
		body map[string]any
	}{
		{"missing nickname", map[string]any{"email": "a@b.com", "password": "Secret@123"}},
		{"missing email", map[string]any{"nickname": "johndoe", "password": "Secret@123"}},
		{"missing password", map[string]any{"nickname": "johndoe", "email": "a@b.com"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doRequest(http.MethodPost, "/api/v1/sign-up", tc.body)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestSignUp_WhenUserIsInvalid_ThenShouldReturn422(t *testing.T) {
	skipIfShort(t)

	cases := []struct {
		name     string
		nickname string
		email    string
		password string
	}{
		{"invalid nickname", "jo", "a@b.com", "Secret@123"},
		{"invalid email", "johndoe", "notanemail", "Secret@123"},
		{"invalid password", "johndoe", "a@b.com", "weak"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doRequest(http.MethodPost, "/api/v1/sign-up", map[string]any{
				"nickname": tc.nickname,
				"email":    tc.email,
				"password": tc.password,
			})

			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, w.Code)
			}
		})
	}
}

func TestSignUp_WhenEmailAlreadyInUse_ThenShouldReturn409(t *testing.T) {
	skipIfShort(t)
	truncateUsers(t)

	signUpUser(t, "johndoe", "john@example.com", "Secret@123")

	w := doRequest(http.MethodPost, "/api/v1/sign-up", map[string]any{
		"nickname": "janedoe",
		"email":    "john@example.com",
		"password": "Secret@123",
	})

	if w.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, w.Code)
	}
	body := decodeBody(t, w)
	if body["error"] != "email already in use" {
		t.Errorf("expected error %q, got %v", "email already in use", body["error"])
	}
}

func TestSignUp_WhenSuccessful_ThenShouldReturn201WithToken(t *testing.T) {
	skipIfShort(t)
	truncateUsers(t)

	w := doRequest(http.MethodPost, "/api/v1/sign-up", map[string]any{
		"nickname": "johndoe",
		"email":    "john@example.com",
		"password": "Secret@123",
	})

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
	body := decodeBody(t, w)
	if body["token"] == nil || body["token"] == "" {
		t.Error("expected non-empty token in response")
	}
}

// --- SignIn ---

func TestSignIn_WhenBodyIsMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	w := doRequest(http.MethodPost, "/api/v1/sign-in", nil)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestSignIn_WhenRequiredFieldsAreMissing_ThenShouldReturn400(t *testing.T) {
	skipIfShort(t)

	cases := []struct {
		name string
		body map[string]any
	}{
		{"missing email", map[string]any{"password": "Secret@123"}},
		{"missing password", map[string]any{"email": "john@example.com"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doRequest(http.MethodPost, "/api/v1/sign-in", tc.body)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestSignIn_WhenEmailNotRegistered_ThenShouldReturn401(t *testing.T) {
	skipIfShort(t)
	truncateUsers(t)

	w := doRequest(http.MethodPost, "/api/v1/sign-in", map[string]any{
		"email":    "unknown@example.com",
		"password": "Secret@123",
	})

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
	body := decodeBody(t, w)
	if body["error"] != "invalid credentials" {
		t.Errorf("expected error %q, got %v", "invalid credentials", body["error"])
	}
}

func TestSignIn_WhenPasswordIsWrong_ThenShouldReturn401(t *testing.T) {
	skipIfShort(t)
	truncateUsers(t)

	signUpUser(t, "johndoe", "john@example.com", "Secret@123")

	w := doRequest(http.MethodPost, "/api/v1/sign-in", map[string]any{
		"email":    "john@example.com",
		"password": "WrongPassword@123",
	})

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
	body := decodeBody(t, w)
	if body["error"] != "invalid credentials" {
		t.Errorf("expected error %q, got %v", "invalid credentials", body["error"])
	}
}

func TestSignIn_WhenSuccessful_ThenShouldReturn200WithToken(t *testing.T) {
	skipIfShort(t)
	truncateUsers(t)

	signUpUser(t, "johndoe", "john@example.com", "Secret@123")

	w := doRequest(http.MethodPost, "/api/v1/sign-in", map[string]any{
		"email":    "john@example.com",
		"password": "Secret@123",
	})

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	body := decodeBody(t, w)
	if body["token"] == nil || body["token"] == "" {
		t.Error("expected non-empty token in response")
	}
}
