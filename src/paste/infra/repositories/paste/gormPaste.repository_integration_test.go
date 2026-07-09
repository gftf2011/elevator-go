package paste

import (
	"context"
	"flag"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

var testDB *gorm.DB
var testRedisClient *goredis.Client

const (
	testCode   = "aB3x9Z1q"
	testUserID = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
)

var testID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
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
		panic(fmt.Sprintf("failed to start postgres container: %v", err))
	}
	defer container.Terminate(ctx)

	host, err := container.Host(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get container host: %v", err))
	}
	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		panic(fmt.Sprintf("failed to get container port: %v", err))
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=test password=test dbname=testdb sslmode=disable",
		host, port.Port(),
	)
	testDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect to postgres: %v", err))
	}

	if err := MigratePasteTable(testDB); err != nil {
		panic(fmt.Sprintf("failed to migrate paste table: %v", err))
	}

	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForListeningPort("6379/tcp"),
		},
		Started: true,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to start redis container: %v", err))
	}
	defer redisContainer.Terminate(ctx)

	redisHost, err := redisContainer.Host(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get redis host: %v", err))
	}
	redisPort, err := redisContainer.MappedPort(ctx, "6379")
	if err != nil {
		panic(fmt.Sprintf("failed to get redis port: %v", err))
	}

	testRedisClient = goredis.NewClient(&goredis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
	})

	os.Exit(m.Run())
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test")
	}
}

func truncatePastes(t *testing.T) {
	t.Helper()
	skipIfShort(t)
	if err := testDB.Exec("TRUNCATE TABLE pastes").Error; err != nil {
		t.Fatalf("failed to truncate pastes table: %v", err)
	}
}

func newTestPaste(t *testing.T, id uuid.UUID, code string, title string) *domain.Paste {
	t.Helper()
	titleVal := title
	paste, err := domain.Paste{}.Existing(
		id, code, testUserID, &titleVal,
		pasteEnums.NEVER, domain.PUBLIC,
		nil, nil, nil, nil,
		time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build test paste: %v", err)
	}
	return paste
}

func TestMigratePasteTable_ThenShouldCreateTrigramExtensionAndIndex(t *testing.T) {
	skipIfShort(t)

	var extExists bool
	if err := testDB.Raw(`SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'pg_trgm')`).Scan(&extExists).Error; err != nil {
		t.Fatalf("failed to check pg_trgm extension: %v", err)
	}
	if !extExists {
		t.Error("expected pg_trgm extension to be installed")
	}

	var idxExists bool
	if err := testDB.Raw(`SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'pastes_title_trgm_idx')`).Scan(&idxExists).Error; err != nil {
		t.Fatalf("failed to check trigram index: %v", err)
	}
	if !idxExists {
		t.Error("expected pastes_title_trgm_idx GIN index to exist")
	}
}

func TestSave_WhenPasteIsValid_ThenShouldPersistWithoutError(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)
	paste := newTestPaste(t, testID, testCode, "My Paste")

	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}
}

func TestSave_WhenPasteIdAlreadyExists_ThenShouldReturnError(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)
	paste := newTestPaste(t, testID, testCode, "My Paste")

	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on first Save: %v", err)
	}
	if err := repo.Save(paste); err == nil {
		t.Fatal("expected error on duplicate Save, got nil")
	}
}

func TestFindByCode_WhenPasteExists_ThenShouldReturnCorrectFields(t *testing.T) {
	truncatePastes(t)

	title := "My Paste"
	folder := "my-folder"
	exposure := domain.PRIVATE

	original, err := domain.Paste{}.Existing(
		testID, testCode, testUserID, &title,
		pasteEnums.ONE_DAY, exposure,
		&folder, nil, nil, nil,
		time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}

	repo := NewGormPasteRepository(testDB)
	if err := repo.Save(original); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode: %v", err)
	}

	if found.ID != testID {
		t.Errorf("expected ID %v, got %v", testID, found.ID)
	}
	if found.Code != testCode {
		t.Errorf("expected Code %q, got %q", testCode, found.Code)
	}
	if found.UserId != testUserID {
		t.Errorf("expected UserId %q, got %q", testUserID, found.UserId)
	}
	if found.Title == nil || *found.Title != title {
		t.Errorf("expected Title %q, got %v", title, found.Title)
	}
	if found.ExpirationType != pasteEnums.ONE_DAY {
		t.Errorf("expected ExpirationType %v, got %v", pasteEnums.ONE_DAY, found.ExpirationType)
	}
	if found.Exposure != domain.PRIVATE {
		t.Errorf("expected Exposure %v, got %v", domain.PRIVATE, found.Exposure)
	}
	if found.Folder == nil || *found.Folder != folder {
		t.Errorf("expected Folder %q, got %v", folder, found.Folder)
	}
	if found.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, got zero value")
	}
}

func TestFindByCode_WhenPasteHasTags_ThenShouldDeserializeTagsCorrectly(t *testing.T) {
	truncatePastes(t)

	title := "Tagged Paste"
	tags := []string{"go", "test", "paste"}

	original, err := domain.Paste{}.Existing(
		testID, testCode, testUserID, &title,
		pasteEnums.NEVER, domain.PUBLIC,
		nil, nil, nil, &tags,
		time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}

	repo := NewGormPasteRepository(testDB)
	if err := repo.Save(original); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode: %v", err)
	}

	if found.Tags == nil {
		t.Fatal("expected Tags to be set, got nil")
	}
	if len(*found.Tags) != 3 {
		t.Fatalf("expected 3 tags, got %d", len(*found.Tags))
	}
	for i, tag := range tags {
		if (*found.Tags)[i] != tag {
			t.Errorf("expected tag[%d] %q, got %q", i, tag, (*found.Tags)[i])
		}
	}
}

func TestFindByCode_WhenPasteHasPasswordAndSalt_ThenShouldReturnThemAsIs(t *testing.T) {
	truncatePastes(t)

	title := "Protected Paste"
	hashedPassword := "bcrypt-hashed-value"
	salt := "random-salt-bytes"

	original, err := domain.Paste{}.Existing(
		testID, testCode, testUserID, &title,
		pasteEnums.NEVER, domain.PUBLIC,
		nil, &hashedPassword, &salt, nil,
		time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}

	repo := NewGormPasteRepository(testDB)
	if err := repo.Save(original); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode: %v", err)
	}

	if found.Password == nil || *found.Password != hashedPassword {
		t.Errorf("expected Password %q, got %v", hashedPassword, found.Password)
	}
	if found.Salt == nil || *found.Salt != salt {
		t.Errorf("expected Salt %q, got %v", salt, found.Salt)
	}
}

func TestFindByCode_WhenPasteHasNullableFieldsUnset_ThenShouldReturnNilForThem(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)
	paste := newTestPaste(t, testID, testCode, "My Paste")

	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode: %v", err)
	}

	if found.Folder != nil {
		t.Errorf("expected Folder nil, got %v", found.Folder)
	}
	if found.Password != nil {
		t.Errorf("expected Password nil, got %v", found.Password)
	}
	if found.Salt != nil {
		t.Errorf("expected Salt nil, got %v", found.Salt)
	}
	if found.Tags != nil {
		t.Errorf("expected Tags nil, got %v", found.Tags)
	}
}

func TestFindPublic_WhenPublicPastesExist_ThenShouldReturnThem(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	paste1 := newTestPaste(t, testID, testCode, "First")
	paste2 := newTestPaste(t, uuid.MustParse("00000000-0000-0000-0000-000000000003"), "aB3x9Z2q", "Second")

	privateTitle := "Private"
	private, err := domain.Paste{}.Existing(
		uuid.MustParse("00000000-0000-0000-0000-000000000002"), "othrCode",
		"b2c3d4e5-f6a7-8901-bcde-f12345678901", &privateTitle,
		pasteEnums.NEVER, domain.PRIVATE, nil, nil, nil, nil, time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build private paste: %v", err)
	}

	for _, p := range []*domain.Paste{paste1, paste2, private} {
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	found, err := repo.FindPublic(10, 0, "")
	if err != nil {
		t.Fatalf("unexpected error on FindPublic: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("expected 2 public pastes, got %d", len(found))
	}
	for _, p := range found {
		if p.Exposure != domain.PUBLIC {
			t.Errorf("expected only public pastes, got exposure %v for code %q", p.Exposure, p.Code)
		}
	}
}

func TestFindPublic_WhenNoPublicPastesExist_ThenShouldReturnEmptySlice(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	found, err := repo.FindPublic(10, 0, "")
	if err != nil {
		t.Fatalf("unexpected error on FindPublic: %v", err)
	}
	if len(found) != 0 {
		t.Fatalf("expected 0 pastes, got %d", len(found))
	}
}

func TestFindPublic_WhenExpiredPublicPastesExist_ThenShouldExcludeThem(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	active := newTestPaste(t, testID, testCode, "Active")

	expiredTitle := "Expired"
	expired, err := domain.Paste{}.Existing(
		uuid.MustParse("00000000-0000-0000-0000-000000000004"), "expCode1",
		testUserID, &expiredTitle,
		pasteEnums.TEN_MINUTES, domain.PUBLIC, nil, nil, nil, nil,
		time.Now().Add(-20*time.Minute),
	)
	if err != nil {
		t.Fatalf("failed to build expired paste: %v", err)
	}

	for _, p := range []*domain.Paste{active, expired} {
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	found, err := repo.FindPublic(10, 0, "")
	if err != nil {
		t.Fatalf("unexpected error on FindPublic: %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("expected 1 non-expired public paste, got %d", len(found))
	}
	if found[0].Code != active.Code {
		t.Errorf("expected paste code %q, got %q", active.Code, found[0].Code)
	}
}

func TestFindPublic_WhenLimitAndOffsetGiven_ThenShouldPaginateInSQL(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	base := time.Now()
	for i, code := range []string{"aB3x9Z1q", "aB3x9Z2q", "aB3x9Z3q"} {
		title := fmt.Sprintf("Paste %d", i)
		p, err := domain.Paste{}.Existing(
			uuid.New(), code, testUserID, &title,
			pasteEnums.NEVER, domain.PUBLIC, nil, nil, nil, nil,
			base.Add(time.Duration(-i)*time.Minute),
		)
		if err != nil {
			t.Fatalf("failed to build paste: %v", err)
		}
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	found, err := repo.FindPublic(2, 1, "")
	if err != nil {
		t.Fatalf("unexpected error on FindPublic: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("expected 2 pastes on the requested page, got %d", len(found))
	}
	if found[0].Code != "aB3x9Z2q" || found[1].Code != "aB3x9Z3q" {
		t.Errorf("expected pastes ordered by created_at desc starting at offset 1, got %q, %q", found[0].Code, found[1].Code)
	}
}

func TestFindPublic_WhenTitleSearchGiven_ThenShouldFilterByTitleCaseInsensitively(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	golang := newTestPaste(t, testID, testCode, "Golang Snippet")
	python := newTestPaste(t, uuid.MustParse("00000000-0000-0000-0000-000000000003"), "aB3x9Z2q", "Python Snippet")

	for _, p := range []*domain.Paste{golang, python} {
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	found, err := repo.FindPublic(10, 0, "golang")
	if err != nil {
		t.Fatalf("unexpected error on FindPublic: %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("expected 1 matching paste, got %d", len(found))
	}
	if found[0].Code != golang.Code {
		t.Errorf("expected paste code %q, got %q", golang.Code, found[0].Code)
	}
}

func TestFindPublic_WhenTitleSearchMatchesNothing_ThenShouldReturnEmptySlice(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	if err := repo.Save(newTestPaste(t, testID, testCode, "Golang Snippet")); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindPublic(10, 0, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error on FindPublic: %v", err)
	}
	if len(found) != 0 {
		t.Fatalf("expected 0 matching pastes, got %d", len(found))
	}
}

func TestCountPublic_WhenTitleSearchGiven_ThenShouldCountOnlyMatchingPastes(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	golang := newTestPaste(t, testID, testCode, "Golang Snippet")
	python := newTestPaste(t, uuid.MustParse("00000000-0000-0000-0000-000000000003"), "aB3x9Z2q", "Python Snippet")

	for _, p := range []*domain.Paste{golang, python} {
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	count, err := repo.CountPublic("snippet")
	if err != nil {
		t.Fatalf("unexpected error on CountPublic: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2, got %d", count)
	}

	count, err = repo.CountPublic("golang")
	if err != nil {
		t.Fatalf("unexpected error on CountPublic: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
}

func TestCountPublic_WhenPublicAndOtherPastesExist_ThenShouldCountOnlyEligiblePublicPastes(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	paste1 := newTestPaste(t, testID, testCode, "First")
	paste2 := newTestPaste(t, uuid.MustParse("00000000-0000-0000-0000-000000000003"), "aB3x9Z2q", "Second")

	privateTitle := "Private"
	private, err := domain.Paste{}.Existing(
		uuid.MustParse("00000000-0000-0000-0000-000000000002"), "othrCode",
		"b2c3d4e5-f6a7-8901-bcde-f12345678901", &privateTitle,
		pasteEnums.NEVER, domain.PRIVATE, nil, nil, nil, nil, time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build private paste: %v", err)
	}

	expiredTitle := "Expired"
	expired, err := domain.Paste{}.Existing(
		uuid.MustParse("00000000-0000-0000-0000-000000000004"), "expCode1",
		testUserID, &expiredTitle,
		pasteEnums.TEN_MINUTES, domain.PUBLIC, nil, nil, nil, nil,
		time.Now().Add(-20*time.Minute),
	)
	if err != nil {
		t.Fatalf("failed to build expired paste: %v", err)
	}

	for _, p := range []*domain.Paste{paste1, paste2, private, expired} {
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	count, err := repo.CountPublic("")
	if err != nil {
		t.Fatalf("unexpected error on CountPublic: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2, got %d", count)
	}
}

func TestCountPublic_WhenNoPublicPastesExist_ThenShouldReturnZero(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	count, err := repo.CountPublic("")
	if err != nil {
		t.Fatalf("unexpected error on CountPublic: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected count 0, got %d", count)
	}
}

func TestFindByUserID_WhenUserHasPastes_ThenShouldReturnThem(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	paste1 := newTestPaste(t, testID, testCode, "First")
	paste2 := newTestPaste(t, uuid.MustParse("00000000-0000-0000-0000-000000000003"), "aB3x9Z2q", "Second")

	otherTitle := "Other"
	other, err := domain.Paste{}.Existing(
		uuid.MustParse("00000000-0000-0000-0000-000000000002"), "othrCode",
		"b2c3d4e5-f6a7-8901-bcde-f12345678901", &otherTitle,
		pasteEnums.NEVER, domain.PUBLIC, nil, nil, nil, nil, time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build other paste: %v", err)
	}

	for _, p := range []*domain.Paste{paste1, paste2, other} {
		if err := repo.Save(p); err != nil {
			t.Fatalf("unexpected error on Save: %v", err)
		}
	}

	found, err := repo.FindByUserID(testUserID)
	if err != nil {
		t.Fatalf("unexpected error on FindByUserID: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("expected 2 pastes for user, got %d", len(found))
	}
}

func TestFindByUserID_WhenUserHasNoPastes_ThenShouldReturnEmptySlice(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	found, err := repo.FindByUserID(testUserID)
	if err != nil {
		t.Fatalf("unexpected error on FindByUserID: %v", err)
	}
	if len(found) != 0 {
		t.Fatalf("expected 0 pastes, got %d", len(found))
	}
}

func TestFindByCode_WhenPasteDoesNotExist_ThenShouldReturnNil(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	found, err := repo.FindByCode("notFound")
	if err != nil {
		t.Fatalf("expected nil error for non-existent paste, got %v", err)
	}
	if found != nil {
		t.Errorf("expected nil paste for non-existent code, got %v", found)
	}
}
