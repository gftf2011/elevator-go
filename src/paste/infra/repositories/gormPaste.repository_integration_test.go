package repositories

import (
	"context"
	"flag"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

var testDB *gorm.DB

const (
	testID     = "aB3x9Z1q"
	testUserID = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:16-alpine",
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

func newTestPaste(t *testing.T, id string, title string) *domain.Paste {
	t.Helper()
	titleVal := title
	paste, err := domain.Paste{}.Existing(
		id,
		testUserID,
		&titleVal,
		"pastes/"+id+".txt",
		pasteEnums.NEVER,
		domain.PUBLIC,
		nil, nil, nil, nil,
		time.Now(),
	)
	if err != nil {
		t.Fatalf("failed to build test paste: %v", err)
	}
	return paste
}

func TestSave_WhenPasteIsValid_ThenShouldPersistWithoutError(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)
	paste := newTestPaste(t, testID, "My Paste")

	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}
}

func TestSave_WhenPasteIdAlreadyExists_ThenShouldReturnError(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)
	paste := newTestPaste(t, testID, "My Paste")

	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on first Save: %v", err)
	}
	if err := repo.Save(paste); err == nil {
		t.Fatal("expected error on duplicate Save, got nil")
	}
}

func TestFindById_WhenPasteExists_ThenShouldReturnCorrectFields(t *testing.T) {
	truncatePastes(t)

	title := "My Paste"
	bucketPath := "pastes/" + testID + ".txt"
	folder := "my-folder"
	exposure := domain.PRIVATE

	original, err := domain.Paste{}.Existing(
		testID, testUserID, &title, bucketPath,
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

	found, err := repo.FindById(testID, &exposure, nil)
	if err != nil {
		t.Fatalf("unexpected error on FindById: %v", err)
	}

	if found.ID != testID {
		t.Errorf("expected ID %q, got %q", testID, found.ID)
	}
	if found.UserId != testUserID {
		t.Errorf("expected UserId %q, got %q", testUserID, found.UserId)
	}
	if found.Title == nil || *found.Title != title {
		t.Errorf("expected Title %q, got %v", title, found.Title)
	}
	if found.BucketPath != bucketPath {
		t.Errorf("expected BucketPath %q, got %q", bucketPath, found.BucketPath)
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

func TestFindById_WhenPasteHasTags_ThenShouldDeserializeTagsCorrectly(t *testing.T) {
	truncatePastes(t)

	title := "Tagged Paste"
	tags := []string{"go", "test", "paste"}

	original, err := domain.Paste{}.Existing(
		testID, testUserID, &title, "pastes/"+testID+".txt",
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

	found, err := repo.FindById(testID, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error on FindById: %v", err)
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

func TestFindById_WhenPasteHasPasswordAndSalt_ThenShouldReturnThemAsIs(t *testing.T) {
	truncatePastes(t)

	title := "Protected Paste"
	hashedPassword := "bcrypt-hashed-value"
	salt := "random-salt-bytes"

	original, err := domain.Paste{}.Existing(
		testID, testUserID, &title, "pastes/"+testID+".txt",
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

	found, err := repo.FindById(testID, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error on FindById: %v", err)
	}

	if found.Password == nil || *found.Password != hashedPassword {
		t.Errorf("expected Password %q, got %v", hashedPassword, found.Password)
	}
	if found.Salt == nil || *found.Salt != salt {
		t.Errorf("expected Salt %q, got %v", salt, found.Salt)
	}
}

func TestFindById_WhenPasteHasNullableFieldsUnset_ThenShouldReturnNilForThem(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)
	paste := newTestPaste(t, testID, "My Paste")

	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindById(testID, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error on FindById: %v", err)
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

func TestFindById_WhenPasteWasCreatedTwoMonthsAgoAndFromIsSet_ThenShouldReturnPaste(t *testing.T) {
	truncatePastes(t)

	title := "Old Paste"
	twoMonthsAgo := time.Now().AddDate(0, -2, 0)

	original, err := domain.Paste{}.Existing(
		testID, testUserID, &title, "pastes/"+testID+".txt",
		pasteEnums.NEVER, domain.PUBLIC,
		nil, nil, nil, nil,
		twoMonthsAgo,
	)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}

	repo := NewGormPasteRepository(testDB)
	if err := repo.Save(original); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindById(testID, nil, &twoMonthsAgo)
	if err != nil {
		t.Fatalf("unexpected error on FindById: %v", err)
	}

	if found.ID != testID {
		t.Errorf("expected ID %q, got %q", testID, found.ID)
	}
	if found.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, got zero value")
	}
}

func TestFindById_WhenPasteWasCreatedTwoMonthsAgoAndFromIsNil_ThenShouldReturnNil(t *testing.T) {
	truncatePastes(t)

	title := "Old Paste"
	twoMonthsAgo := time.Now().AddDate(0, -2, 0)

	original, err := domain.Paste{}.Existing(
		testID, testUserID, &title, "pastes/"+testID+".txt",
		pasteEnums.NEVER, domain.PUBLIC,
		nil, nil, nil, nil,
		twoMonthsAgo,
	)
	if err != nil {
		t.Fatalf("failed to build paste: %v", err)
	}

	repo := NewGormPasteRepository(testDB)
	if err := repo.Save(original); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindById(testID, nil, nil)
	if err != nil {
		t.Fatalf("expected nil error when paste is outside the default range, got %v", err)
	}
	if found != nil {
		t.Errorf("expected nil paste when outside the default range, got %v", found)
	}
}

func TestFindById_WhenPasteDoesNotExist_ThenShouldReturnNil(t *testing.T) {
	truncatePastes(t)

	repo := NewGormPasteRepository(testDB)

	found, err := repo.FindById("notFound", nil, nil)
	if err != nil {
		t.Fatalf("expected nil error for non-existent paste, got %v", err)
	}
	if found != nil {
		t.Errorf("expected nil paste for non-existent ID, got %v", found)
	}
}
