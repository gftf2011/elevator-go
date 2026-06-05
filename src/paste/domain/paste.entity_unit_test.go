package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

func TestNewPaste_WhenCreatedWithFullParameters_ThenShouldReturnNewPaste(t *testing.T) {
	code := "aB3x9Z1q"
	userId := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	title := "My Paste"
	bucketPath := "pastes/aB3x9Z1q.txt"
	folder := "my-folder"
	password := "Secret@123"
	tags := []string{"go", "test"}

	before := time.Now()
	paste, err := Paste{}.New(code, userId, &title, bucketPath, nil, PUBLIC, &folder, &password, &tags)
	after := time.Now()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.ID == uuid.Nil {
		t.Error("expected ID to be a non-nil UUID")
	}
	if paste.Code != code {
		t.Errorf("expected Code %q, got %q", code, paste.Code)
	}
	if paste.UserId != userId {
		t.Errorf("expected UserId %q, got %q", userId, paste.UserId)
	}
	if paste.Title == nil || *paste.Title != title {
		t.Errorf("expected Title %q, got %v", title, paste.Title)
	}
	if paste.BucketPath != bucketPath {
		t.Errorf("expected BucketPath %q, got %q", bucketPath, paste.BucketPath)
	}
	if paste.CreatedAt.Before(before) || paste.CreatedAt.After(after) {
		t.Errorf("expected CreatedAt between %v and %v, got %v", before, after, paste.CreatedAt)
	}
	if paste.ExpirationType != pasteEnums.NEVER {
		t.Errorf("expected ExpirationType %v, got %v", pasteEnums.NEVER, paste.ExpirationType)
	}
	if paste.Folder == nil || *paste.Folder != folder {
		t.Errorf("expected Folder %q, got %v", folder, paste.Folder)
	}
	if paste.Password == nil {
		t.Error("expected Password to be set, got nil")
	}
	if paste.Salt == nil {
		t.Error("expected Salt to be set, got nil")
	}
	if paste.Tags == nil || len(*paste.Tags) != 2 || (*paste.Tags)[0] != "go" || (*paste.Tags)[1] != "test" {
		t.Errorf("expected Tags %v, got %v", tags, paste.Tags)
	}
}

func TestNewPaste_WhenCreatedWithMinimalParameters_ThenShouldReturnNewPaste(t *testing.T) {
	code := "aB3x9Z1q"
	userId := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	bucketPath := "pastes/aB3x9Z1q.txt"

	paste, err := Paste{}.New(code, userId, nil, bucketPath, nil, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.ID == uuid.Nil {
		t.Error("expected ID to be a non-nil UUID")
	}
	if paste.Code != code {
		t.Errorf("expected Code %q, got %q", code, paste.Code)
	}
	if paste.UserId != userId {
		t.Errorf("expected UserId %q, got %q", userId, paste.UserId)
	}
	if paste.Title == nil || *paste.Title != "UNTITLED" {
		t.Errorf("expected Title %q, got %v", "UNTITLED", paste.Title)
	}
	if paste.BucketPath != bucketPath {
		t.Errorf("expected BucketPath %q, got %q", bucketPath, paste.BucketPath)
	}
	if paste.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, got zero value")
	}
	if paste.ExpirationType != pasteEnums.NEVER {
		t.Errorf("expected ExpirationType %v, got %v", pasteEnums.NEVER, paste.ExpirationType)
	}
	if paste.Folder != nil {
		t.Errorf("expected Folder nil, got %v", paste.Folder)
	}
	if paste.Password != nil {
		t.Errorf("expected Password nil, got %v", paste.Password)
	}
	if paste.Salt != nil {
		t.Errorf("expected Salt nil, got %v", paste.Salt)
	}
	if paste.Tags != nil {
		t.Errorf("expected Tags nil, got %v", paste.Tags)
	}
}

func TestVerifyPassword_WhenPasswordIsCorrect_ThenShouldReturnTrue(t *testing.T) {
	password := "Secret@123"
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, &password, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !paste.VerifyPassword(password) {
		t.Error("expected VerifyPassword to return true for correct password")
	}
}

func TestVerifyPassword_WhenPasswordIsWrong_ThenShouldReturnFalse(t *testing.T) {
	password := "Secret@123"
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, &password, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if paste.VerifyPassword("wrong-password") {
		t.Error("expected VerifyPassword to return false for wrong password")
	}
}

func TestVerifyPassword_WhenNoPasswordIsSet_ThenShouldReturnFalse(t *testing.T) {
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if paste.VerifyPassword("any-password") {
		t.Error("expected VerifyPassword to return false when no password is set")
	}
}

func TestNewPaste_WhenTitleIsNotPassed_ThenShouldDefaultToUntitled(t *testing.T) {
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.Title == nil || *paste.Title != "UNTITLED" {
		t.Errorf("expected Title %q, got %v", "UNTITLED", paste.Title)
	}
}

func TestNewPaste_WhenTitleIsEmpty_ThenShouldReturnError(t *testing.T) {
	title := ""
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, nil, nil)

	if err == nil {
		t.Error("expected error for empty title, got nil")
	}
}

func TestNewPaste_WhenTitleExceeds100Characters_ThenShouldReturnError(t *testing.T) {
	title := string(make([]byte, 101))
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, nil, nil)

	if err == nil {
		t.Error("expected error for title exceeding 100 characters, got nil")
	}
}

func TestNewPaste_WhenTitleIsExactly100Characters_ThenShouldReturnNewPaste(t *testing.T) {
	title := string(make([]byte, 100))
	for i := range title {
		title = title[:i] + "a" + title[i+1:]
	}
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", nil, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error for title of exactly 100 characters: %v", err)
	}
}

func TestExistingPaste_WhenCreatedWithFullParameters_ThenShouldReturnPasteWithGivenValues(t *testing.T) {
	id := uuid.New()
	code := "aB3x9Z1q"
	userId := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	title := "My Paste"
	bucketPath := "pastes/aB3x9Z1q.txt"
	folder := "my-folder"
	hashedPassword := "already-hashed"
	salt := "some-salt"
	tags := []string{"go", "test"}
	createdAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	paste, err := Paste{}.Existing(id, code, userId, &title, bucketPath, pasteEnums.ONE_DAY, PUBLIC, &folder, &hashedPassword, &salt, &tags, createdAt)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.ID != id {
		t.Errorf("expected ID %v, got %v", id, paste.ID)
	}
	if paste.Code != code {
		t.Errorf("expected Code %q, got %q", code, paste.Code)
	}
	if paste.UserId != userId {
		t.Errorf("expected UserId %q, got %q", userId, paste.UserId)
	}
	if paste.Title == nil || *paste.Title != title {
		t.Errorf("expected Title %q, got %v", title, paste.Title)
	}
	if paste.BucketPath != bucketPath {
		t.Errorf("expected BucketPath %q, got %q", bucketPath, paste.BucketPath)
	}
	if !paste.CreatedAt.Equal(createdAt) {
		t.Errorf("expected CreatedAt %v, got %v", createdAt, paste.CreatedAt)
	}
	if paste.ExpirationType != pasteEnums.ONE_DAY {
		t.Errorf("expected ExpirationType %v, got %v", pasteEnums.ONE_DAY, paste.ExpirationType)
	}
	if paste.Exposure != PUBLIC {
		t.Errorf("expected Exposure %v, got %v", PUBLIC, paste.Exposure)
	}
	if paste.Folder == nil || *paste.Folder != folder {
		t.Errorf("expected Folder %q, got %v", folder, paste.Folder)
	}
	if paste.Password == nil || *paste.Password != hashedPassword {
		t.Errorf("expected Password %q, got %v", hashedPassword, paste.Password)
	}
	if paste.Salt == nil || *paste.Salt != salt {
		t.Errorf("expected Salt %q, got %v", salt, paste.Salt)
	}
	if paste.Tags == nil || len(*paste.Tags) != 2 {
		t.Errorf("expected 2 tags, got %v", paste.Tags)
	}
}

func TestExistingPaste_WhenCreatedWithMinimalParameters_ThenShouldReturnPaste(t *testing.T) {
	title := "My Paste"
	createdAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	paste, err := Paste{}.Existing(uuid.New(), "aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", pasteEnums.NEVER, PUBLIC, nil, nil, nil, nil, createdAt)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.Folder != nil {
		t.Errorf("expected Folder nil, got %v", paste.Folder)
	}
	if paste.Password != nil {
		t.Errorf("expected Password nil, got %v", paste.Password)
	}
	if paste.Salt != nil {
		t.Errorf("expected Salt nil, got %v", paste.Salt)
	}
	if paste.Tags != nil {
		t.Errorf("expected Tags nil, got %v", paste.Tags)
	}
}

func TestExistingPaste_WhenCreated_ThenShouldNotPushEvents(t *testing.T) {
	title := "My Paste"
	createdAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	paste, err := Paste{}.Existing(uuid.New(), "aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", pasteEnums.NEVER, PUBLIC, nil, nil, nil, nil, createdAt)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if events := paste.PullEvents(); len(events) != 0 {
		t.Errorf("expected no events, got %d", len(events))
	}
}

func TestExistingPaste_WhenPasswordIsProvided_ThenShouldStoreItAsIs(t *testing.T) {
	title := "My Paste"
	hashedPassword := "already-hashed-value"
	salt := "some-salt"
	createdAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	paste, err := Paste{}.Existing(uuid.New(), "aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", pasteEnums.NEVER, PUBLIC, nil, &hashedPassword, &salt, nil, createdAt)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.Password == nil || *paste.Password != hashedPassword {
		t.Errorf("expected Password stored as-is %q, got %v", hashedPassword, paste.Password)
	}
	if paste.Salt == nil || *paste.Salt != salt {
		t.Errorf("expected Salt stored as-is %q, got %v", salt, paste.Salt)
	}
}

func TestExistingPaste_WhenTitleIsEmpty_ThenShouldReturnError(t *testing.T) {
	title := ""
	createdAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	_, err := Paste{}.Existing(uuid.New(), "aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "pastes/aB3x9Z1q.txt", pasteEnums.NEVER, PUBLIC, nil, nil, nil, nil, createdAt)

	if err == nil {
		t.Error("expected error for empty title, got nil")
	}
}

func TestIsExpired_WhenExpirationTypeIsNever_ThenShouldReturnFalse(t *testing.T) {
	paste := &Paste{
		CreatedAt:      time.Now().Add(-100 * 365 * 24 * time.Hour),
		ExpirationType: pasteEnums.NEVER,
	}

	if paste.IsExpired() {
		t.Error("expected IsExpired to return false for pasteEnums.NEVER expiration type")
	}
}

func TestIsExpired_WhenExpirationTypeIsBurnAfterRead_ThenShouldReturnFalse(t *testing.T) {
	paste := &Paste{
		CreatedAt:      time.Now().Add(-100 * 365 * 24 * time.Hour),
		ExpirationType: pasteEnums.BURN_AFTER_READ,
	}

	if paste.IsExpired() {
		t.Error("expected IsExpired to return false for pasteEnums.BURN_AFTER_READ expiration type")
	}
}

func TestIsExpired_WhenPasteIsNotYetExpired_ThenShouldReturnFalse(t *testing.T) {
	paste := &Paste{
		CreatedAt:      time.Now().Add(-5 * time.Minute),
		ExpirationType: pasteEnums.TEN_MINUTES,
	}

	if paste.IsExpired() {
		t.Error("expected IsExpired to return false when paste has not yet expired")
	}
}

func TestIsExpired_WhenPasteHasExpired_ThenShouldReturnTrue(t *testing.T) {
	cases := []struct {
		name           string
		expirationType pasteEnums.EXPIRATION_TYPE
		createdAt      time.Time
	}{
		{"pasteEnums.TEN_MINUTES", pasteEnums.TEN_MINUTES, time.Now().Add(-(10*time.Minute + time.Second))},
		{"pasteEnums.ONE_HOUR", pasteEnums.ONE_HOUR, time.Now().Add(-(time.Hour + time.Second))},
		{"pasteEnums.ONE_DAY", pasteEnums.ONE_DAY, time.Now().Add(-(24*time.Hour + time.Second))},
		{"pasteEnums.ONE_WEEK", pasteEnums.ONE_WEEK, time.Now().Add(-(7*24*time.Hour + time.Second))},
		{"pasteEnums.TWO_WEEKS", pasteEnums.TWO_WEEKS, time.Now().Add(-(14*24*time.Hour + time.Second))},
		{"pasteEnums.ONE_MONTH", pasteEnums.ONE_MONTH, time.Now().Add(-(30*24*time.Hour + time.Second))},
		{"pasteEnums.TWO_MONTHS", pasteEnums.TWO_MONTHS, time.Now().Add(-(60*24*time.Hour + time.Second))},
		{"pasteEnums.SIX_MONTHS", pasteEnums.SIX_MONTHS, time.Now().Add(-(180*24*time.Hour + time.Second))},
		{"pasteEnums.ONE_YEAR", pasteEnums.ONE_YEAR, time.Now().Add(-(365*24*time.Hour + time.Second))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			paste := &Paste{
				CreatedAt:      tc.createdAt,
				ExpirationType: tc.expirationType,
			}

			if !paste.IsExpired() {
				t.Errorf("expected IsExpired to return true for %s expiration type", tc.name)
			}
		})
	}
}
