package domain

import (
	"testing"
	"time"
)

func TestNewPaste_WhenCreatedWithFullParameters_ThenShouldReturnNewPaste(t *testing.T) {
	id := "aB3x9Z1q"
	userId := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	title := "My Paste"
	text := "Hello, World!"
	folder := "my-folder"
	password := "secret"
	tags := []string{"go", "test"}

	before := time.Now()
	paste, err := Paste{}.New(id, userId, &title, text, NEVER, PUBLIC, &folder, &password, &tags)
	after := time.Now()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.ID != id {
		t.Errorf("expected ID %q, got %q", id, paste.ID)
	}
	if paste.UserId != userId {
		t.Errorf("expected UserId %q, got %q", userId, paste.UserId)
	}
	if paste.Title == nil || *paste.Title != title {
		t.Errorf("expected Title %q, got %v", title, paste.Title)
	}
	if paste.Text != text {
		t.Errorf("expected Text %q, got %q", text, paste.Text)
	}
	if paste.CreatedAt.Before(before) || paste.CreatedAt.After(after) {
		t.Errorf("expected CreatedAt between %v and %v, got %v", before, after, paste.CreatedAt)
	}
	if paste.ExpirationType != NEVER {
		t.Errorf("expected ExpirationType %v, got %v", NEVER, paste.ExpirationType)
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
	id := "aB3x9Z1q"
	userId := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	text := "Hello, World!"

	paste, err := Paste{}.New(id, userId, nil, text, NEVER, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.ID != id {
		t.Errorf("expected ID %q, got %q", id, paste.ID)
	}
	if paste.UserId != userId {
		t.Errorf("expected UserId %q, got %q", userId, paste.UserId)
	}
	if paste.Title == nil || *paste.Title != "UNTITLED" {
		t.Errorf("expected Title %q, got %v", "UNTITLED", paste.Title)
	}
	if paste.Text != text {
		t.Errorf("expected Text %q, got %q", text, paste.Text)
	}
	if paste.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, got zero value")
	}
	if paste.ExpirationType != NEVER {
		t.Errorf("expected ExpirationType %v, got %v", NEVER, paste.ExpirationType)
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
	password := "secret"
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "text", NEVER, PUBLIC, nil, &password, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !paste.VerifyPassword(password) {
		t.Error("expected VerifyPassword to return true for correct password")
	}
}

func TestVerifyPassword_WhenPasswordIsWrong_ThenShouldReturnFalse(t *testing.T) {
	password := "secret"
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "text", NEVER, PUBLIC, nil, &password, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if paste.VerifyPassword("wrong-password") {
		t.Error("expected VerifyPassword to return false for wrong password")
	}
}

func TestVerifyPassword_WhenNoPasswordIsSet_ThenShouldReturnFalse(t *testing.T) {
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "text", NEVER, PUBLIC, nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if paste.VerifyPassword("any-password") {
		t.Error("expected VerifyPassword to return false when no password is set")
	}
}

func TestNewPaste_WhenTitleIsNotPassed_ThenShouldDefaultToUntitled(t *testing.T) {
	paste, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "text", NEVER, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if paste.Title == nil || *paste.Title != "UNTITLED" {
		t.Errorf("expected Title %q, got %v", "UNTITLED", paste.Title)
	}
}

func TestNewPaste_WhenTitleIsEmpty_ThenShouldReturnError(t *testing.T) {
	title := ""
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "text", NEVER, PUBLIC, nil, nil, nil)

	if err == nil {
		t.Error("expected error for empty title, got nil")
	}
}

func TestNewPaste_WhenTitleExceeds100Characters_ThenShouldReturnError(t *testing.T) {
	title := string(make([]byte, 101))
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "text", NEVER, PUBLIC, nil, nil, nil)

	if err == nil {
		t.Error("expected error for title exceeding 100 characters, got nil")
	}
}

func TestNewPaste_WhenTitleIsExactly100Characters_ThenShouldReturnNewPaste(t *testing.T) {
	title := string(make([]byte, 100))
	for i := range title {
		title = title[:i] + "a" + title[i+1:]
	}
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", &title, "text", NEVER, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error for title of exactly 100 characters: %v", err)
	}
}

func TestNewPaste_WhenTextIsEmpty_ThenShouldReturnError(t *testing.T) {
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, "", NEVER, PUBLIC, nil, nil, nil)

	if err == nil {
		t.Error("expected error for empty text, got nil")
	}
}

func TestNewPaste_WhenTextExceeds10000Characters_ThenShouldReturnError(t *testing.T) {
	text := string(make([]byte, 10001))
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, text, NEVER, PUBLIC, nil, nil, nil)

	if err == nil {
		t.Error("expected error for text exceeding 10000 characters, got nil")
	}
}

func TestNewPaste_WhenTextIsExactly10000Characters_ThenShouldReturnNewPaste(t *testing.T) {
	text := string(make([]byte, 10000))
	for i := range text {
		text = text[:i] + "a" + text[i+1:]
	}
	_, err := Paste{}.New("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", nil, text, NEVER, PUBLIC, nil, nil, nil)

	if err != nil {
		t.Fatalf("unexpected error for text of exactly 10000 characters: %v", err)
	}
}

func TestIsExpired_WhenExpirationTypeIsNever_ThenShouldReturnFalse(t *testing.T) {
	paste := &Paste{
		CreatedAt:      time.Now().Add(-100 * 365 * 24 * time.Hour),
		ExpirationType: NEVER,
	}

	if paste.IsExpired() {
		t.Error("expected IsExpired to return false for NEVER expiration type")
	}
}

func TestIsExpired_WhenExpirationTypeIsBurnAfterRead_ThenShouldReturnFalse(t *testing.T) {
	paste := &Paste{
		CreatedAt:      time.Now().Add(-100 * 365 * 24 * time.Hour),
		ExpirationType: BURN_AFTER_READ,
	}

	if paste.IsExpired() {
		t.Error("expected IsExpired to return false for BURN_AFTER_READ expiration type")
	}
}

func TestIsExpired_WhenPasteIsNotYetExpired_ThenShouldReturnFalse(t *testing.T) {
	paste := &Paste{
		CreatedAt:      time.Now().Add(-5 * time.Minute),
		ExpirationType: TEN_MINUTES,
	}

	if paste.IsExpired() {
		t.Error("expected IsExpired to return false when paste has not yet expired")
	}
}

func TestIsExpired_WhenPasteHasExpired_ThenShouldReturnTrue(t *testing.T) {
	cases := []struct {
		name           string
		expirationType EXPIRATION_TYPE
		createdAt      time.Time
	}{
		{"TEN_MINUTES", TEN_MINUTES, time.Now().Add(-(10*time.Minute + time.Second))},
		{"ONE_HOUR", ONE_HOUR, time.Now().Add(-(time.Hour + time.Second))},
		{"ONE_DAY", ONE_DAY, time.Now().Add(-(24*time.Hour + time.Second))},
		{"ONE_WEEK", ONE_WEEK, time.Now().Add(-(7*24*time.Hour + time.Second))},
		{"TWO_WEEKS", TWO_WEEKS, time.Now().Add(-(14*24*time.Hour + time.Second))},
		{"ONE_MONTH", ONE_MONTH, time.Now().Add(-(30*24*time.Hour + time.Second))},
		{"TWO_MONTHS", TWO_MONTHS, time.Now().Add(-(60*24*time.Hour + time.Second))},
		{"SIX_MONTHS", SIX_MONTHS, time.Now().Add(-(180*24*time.Hour + time.Second))},
		{"ONE_YEAR", ONE_YEAR, time.Now().Add(-(365*24*time.Hour + time.Second))},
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
