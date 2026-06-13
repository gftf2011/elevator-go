package domain

import (
	"strings"
	"testing"
	"time"
)

const (
	validNickname = "johndoe"
	validEmail    = "john@example.com"
	validPassword = "Secret@123"
)

func TestNew_WhenInputIsValid_ThenShouldReturnUser(t *testing.T) {
	user, err := User{}.New(validNickname, validEmail, validPassword)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID == "" {
		t.Error("expected ID to be set, got empty string")
	}
	if user.Nickname != validNickname {
		t.Errorf("expected Nickname %q, got %q", validNickname, user.Nickname)
	}
	if user.Email != validEmail {
		t.Errorf("expected Email %q, got %q", validEmail, user.Email)
	}
	if user.Password == "" {
		t.Error("expected Password to be hashed, got empty string")
	}
	if user.Password == validPassword {
		t.Error("expected Password to be hashed, got plaintext")
	}
	if user.Salt == "" {
		t.Error("expected Salt to be set, got empty string")
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, got zero value")
	}
}

func TestNew_WhenNicknameIsTooShort_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New("jo", validEmail, validPassword)

	if err == nil {
		t.Fatal("expected error for short nickname, got nil")
	}
	if !strings.Contains(err.Error(), "invalid nickname") {
		t.Errorf("expected nickname error, got %q", err.Error())
	}
}

func TestNew_WhenNicknameIsTooLong_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(strings.Repeat("a", 41), validEmail, validPassword)

	if err == nil {
		t.Fatal("expected error for long nickname, got nil")
	}
	if !strings.Contains(err.Error(), "invalid nickname") {
		t.Errorf("expected nickname error, got %q", err.Error())
	}
}

func TestNew_WhenNicknameIsNotAlphanumeric_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New("john doe!", validEmail, validPassword)

	if err == nil {
		t.Fatal("expected error for non-alphanumeric nickname, got nil")
	}
	if !strings.Contains(err.Error(), "invalid nickname") {
		t.Errorf("expected nickname error, got %q", err.Error())
	}
}

func TestNew_WhenEmailIsEmpty_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, "", validPassword)

	if err == nil {
		t.Fatal("expected error for empty email, got nil")
	}
	if !strings.Contains(err.Error(), "invalid email") {
		t.Errorf("expected email error, got %q", err.Error())
	}
}

func TestNew_WhenEmailIsInvalid_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, "notanemail", validPassword)

	if err == nil {
		t.Fatal("expected error for invalid email, got nil")
	}
	if !strings.Contains(err.Error(), "invalid email") {
		t.Errorf("expected email error, got %q", err.Error())
	}
}

func TestNew_WhenPasswordIsTooShort_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, validEmail, "Ab1!")

	if err == nil {
		t.Fatal("expected error for short password, got nil")
	}
	if !strings.Contains(err.Error(), "invalid password") {
		t.Errorf("expected password error, got %q", err.Error())
	}
}

func TestNew_WhenPasswordHasNoUppercase_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, validEmail, "secret@123")

	if err == nil {
		t.Fatal("expected error for password without uppercase, got nil")
	}
	if !strings.Contains(err.Error(), "invalid password") {
		t.Errorf("expected password error, got %q", err.Error())
	}
}

func TestNew_WhenPasswordHasNoLowercase_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, validEmail, "SECRET@123")

	if err == nil {
		t.Fatal("expected error for password without lowercase, got nil")
	}
	if !strings.Contains(err.Error(), "invalid password") {
		t.Errorf("expected password error, got %q", err.Error())
	}
}

func TestNew_WhenPasswordHasNoDigit_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, validEmail, "Secret@abc")

	if err == nil {
		t.Fatal("expected error for password without digit, got nil")
	}
	if !strings.Contains(err.Error(), "invalid password") {
		t.Errorf("expected password error, got %q", err.Error())
	}
}

func TestNew_WhenPasswordHasNoSpecialChar_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.New(validNickname, validEmail, "Secret1234")

	if err == nil {
		t.Fatal("expected error for password without special character, got nil")
	}
	if !strings.Contains(err.Error(), "invalid password") {
		t.Errorf("expected password error, got %q", err.Error())
	}
}

func TestVerifyPassword_WhenPasswordIsCorrect_ThenShouldReturnTrue(t *testing.T) {
	user, err := User{}.New(validNickname, validEmail, validPassword)
	if err != nil {
		t.Fatalf("unexpected error creating user: %v", err)
	}

	if !user.VerifyPassword(validPassword) {
		t.Error("expected VerifyPassword to return true for correct password")
	}
}

func TestVerifyPassword_WhenPasswordIsWrong_ThenShouldReturnFalse(t *testing.T) {
	user, err := User{}.New(validNickname, validEmail, validPassword)
	if err != nil {
		t.Fatalf("unexpected error creating user: %v", err)
	}

	if user.VerifyPassword("Wrong@999") {
		t.Error("expected VerifyPassword to return false for wrong password")
	}
}

func TestExisting_WhenInputIsValid_ThenShouldReturnUser(t *testing.T) {
	id := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	createdAt := time.Now()

	user, err := User{}.Existing(id, validNickname, validEmail, "hashedpw", "somesalt", createdAt)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != id {
		t.Errorf("expected ID %q, got %q", id, user.ID)
	}
	if user.Nickname != validNickname {
		t.Errorf("expected Nickname %q, got %q", validNickname, user.Nickname)
	}
	if user.Email != validEmail {
		t.Errorf("expected Email %q, got %q", validEmail, user.Email)
	}
	if user.Password != "hashedpw" {
		t.Errorf("expected Password %q, got %q", "hashedpw", user.Password)
	}
	if user.Salt != "somesalt" {
		t.Errorf("expected Salt %q, got %q", "somesalt", user.Salt)
	}
	if !user.CreatedAt.Equal(createdAt) {
		t.Errorf("expected CreatedAt %v, got %v", createdAt, user.CreatedAt)
	}
}

func TestExisting_WhenIDIsInvalid_ThenShouldReturnError(t *testing.T) {
	_, err := User{}.Existing("not-a-uuid", validNickname, validEmail, "hashedpw", "somesalt", time.Now())

	if err == nil {
		t.Fatal("expected error for invalid UUID, got nil")
	}
	if !strings.Contains(err.Error(), "invalid id") {
		t.Errorf("expected id error, got %q", err.Error())
	}
}
