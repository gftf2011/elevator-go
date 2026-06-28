package pasteurl

import (
	"context"
	"flag"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
)

var testDB *gorm.DB

const (
	testID         = "00000000-0000-0000-0000-000000000001"
	testPasteCode  = "aB3x9Z1q"
	testBucketPath = "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt"
	testUserID     = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
)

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

	if err := MigratePasteUrlTable(testDB); err != nil {
		panic(fmt.Sprintf("failed to migrate paste_urls table: %v", err))
	}

	if err := testDB.Exec(`CREATE TABLE IF NOT EXISTS pastes (code VARCHAR NOT NULL PRIMARY KEY)`).Error; err != nil {
		panic(fmt.Sprintf("failed to create stub pastes table: %v", err))
	}

	os.Exit(m.Run())
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test")
	}
}

func truncatePasteUrls(t *testing.T) {
	t.Helper()
	skipIfShort(t)
	if err := testDB.Exec("TRUNCATE TABLE paste_urls").Error; err != nil {
		t.Fatalf("failed to truncate paste_urls table: %v", err)
	}
}

func saveTestPasteUrl(t *testing.T, repo *GormPasteUrlRepository, id, code, userID string, createdAt time.Time) {
	t.Helper()
	if err := repo.Save(pasteRepositories.PasteUrl{
		ID:         uuid.MustParse(id),
		Code:       code,
		BucketPath: testBucketPath,
		UserID:     userID,
		CreatedAt:  createdAt,
	}); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}
}

func TestSave_WhenPasteUrlIsValid_ThenShouldPersistWithoutError(t *testing.T) {
	truncatePasteUrls(t)

	repo := NewGormPasteUrlRepository(testDB)

	err := repo.Save(pasteRepositories.PasteUrl{
		ID:         uuid.MustParse(testID),
		Code:       testPasteCode,
		BucketPath: testBucketPath,
		UserID:     testUserID,
		CreatedAt:  time.Now(),
	})

	if err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}
}

func TestSave_WhenPasteCodeAlreadyExists_ThenShouldReturnError(t *testing.T) {
	truncatePasteUrls(t)

	repo := NewGormPasteUrlRepository(testDB)

	saveTestPasteUrl(t, repo, testID, testPasteCode, testUserID, time.Now())

	err := repo.Save(pasteRepositories.PasteUrl{
		ID:         uuid.MustParse("00000000-0000-0000-0000-000000000002"),
		Code:       testPasteCode,
		BucketPath: testBucketPath,
		UserID:     testUserID,
		CreatedAt:  time.Now(),
	})
	if err == nil {
		t.Fatal("expected error on duplicate paste_code Save, got nil")
	}
}

func TestFindByCode_WhenPasteUrlExists_ThenShouldReturnCorrectFields(t *testing.T) {
	truncatePasteUrls(t)

	repo := NewGormPasteUrlRepository(testDB)
	createdAt := time.Now().UTC().Truncate(time.Millisecond)

	saveTestPasteUrl(t, repo, testID, testPasteCode, testUserID, createdAt)

	found, err := repo.FindByCode(testPasteCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode: %v", err)
	}
	if found == nil {
		t.Fatal("expected paste url, got nil")
	}
	if found.ID != uuid.MustParse(testID) {
		t.Errorf("expected ID %q, got %q", testID, found.ID)
	}
	if found.Code != testPasteCode {
		t.Errorf("expected Code %q, got %q", testPasteCode, found.Code)
	}
	if found.BucketPath != testBucketPath {
		t.Errorf("expected BucketPath %q, got %q", testBucketPath, found.BucketPath)
	}
	if found.UserID != testUserID {
		t.Errorf("expected UserID %q, got %q", testUserID, found.UserID)
	}
}

func TestFindByCode_WhenPasteUrlDoesNotExist_ThenShouldReturnNil(t *testing.T) {
	truncatePasteUrls(t)

	repo := NewGormPasteUrlRepository(testDB)

	found, err := repo.FindByCode("notExist")
	if err != nil {
		t.Fatalf("expected nil error for non-existent paste url, got %v", err)
	}
	if found != nil {
		t.Errorf("expected nil for non-existent paste url, got %v", found)
	}
}

func TestDeleteOrphanedBefore_WhenOrphanedRecordsExist_ThenShouldDeleteThem(t *testing.T) {
	truncatePasteUrls(t)

	repo := NewGormPasteUrlRepository(testDB)
	old := time.Now().Add(-2 * time.Hour)

	saveTestPasteUrl(t, repo, testID, testPasteCode, testUserID, old)

	deleted, err := repo.DeleteOrphanedBefore(time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deleted != 1 {
		t.Errorf("expected 1 deleted row, got %d", deleted)
	}

	found, err := repo.FindByCode(testPasteCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode after delete: %v", err)
	}
	if found != nil {
		t.Error("expected record to be deleted, but it still exists")
	}
}

func TestDeleteOrphanedBefore_WhenRecordIsRecent_ThenShouldNotDelete(t *testing.T) {
	truncatePasteUrls(t)

	repo := NewGormPasteUrlRepository(testDB)

	saveTestPasteUrl(t, repo, testID, testPasteCode, testUserID, time.Now())

	deleted, err := repo.DeleteOrphanedBefore(time.Now().Add(-1 * time.Hour))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deleted != 0 {
		t.Errorf("expected 0 deleted rows for recent record, got %d", deleted)
	}
}
