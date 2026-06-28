package usecases

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
)

var validPasteUrlForGet = &pasteRepositories.PasteUrl{
	ID:         uuid.MustParse("00000000-0000-0000-0000-000000000010"),
	Code:       "aB3x9Z1q",
	BucketPath: "http://localhost:9000/paste-bucket/paste/final/aB3x9Z1q.txt",
	UserID:     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
}

func strPtr(s string) *string { return &s }

func newPublicPaste(code, userID string) *pasteDomain.Paste {
	p, _ := pasteDomain.Paste{}.Existing(
		uuid.New(), code, userID, strPtr("Test Paste"),
		pasteEnums.NEVER, pasteDomain.PUBLIC,
		nil, nil, nil, nil, time.Now(),
	)
	return p
}

func newPrivatePaste(code, ownerID string) *pasteDomain.Paste {
	p, _ := pasteDomain.Paste{}.Existing(
		uuid.New(), code, ownerID, strPtr("Test Paste"),
		pasteEnums.NEVER, pasteDomain.PRIVATE,
		nil, nil, nil, nil, time.Now(),
	)
	return p
}

func newExpiredPaste(code, userID string) *pasteDomain.Paste {
	p, _ := pasteDomain.Paste{}.Existing(
		uuid.New(), code, userID, strPtr("Test Paste"),
		pasteEnums.TEN_MINUTES, pasteDomain.PUBLIC,
		nil, nil, nil, nil, time.Now().Add(-1*time.Hour),
	)
	return p
}

func newBurnAfterReadPaste(code, userID string) *pasteDomain.Paste {
	p, _ := pasteDomain.Paste{}.Existing(
		uuid.New(), code, userID, strPtr("Test Paste"),
		pasteEnums.BURN_AFTER_READ, pasteDomain.PUBLIC,
		nil, nil, nil, nil, time.Now(),
	)
	return p
}

func newPasswordPaste(code, userID, password string) *pasteDomain.Paste {
	p, _ := pasteDomain.Paste{}.New(
		code, userID, nil, nil, pasteDomain.PUBLIC, nil, &password, nil,
	)
	return p
}

func newGetUow(pasteRepo *mockPasteRepository, pasteUrlRepo *mockPasteUrlRepository) *mockUnitOfWork {
	return &mockUnitOfWork{pasteRepo: pasteRepo, pasteUrlRepo: pasteUrlRepo, userRepo: &mockUserRepository{}}
}

func TestGetPaste_WhenPasteIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPasteUseCase(
		newGetUow(&mockPasteRepository{existing: nil}, &mockPasteUrlRepository{pasteUrl: validPasteUrlForGet}),
		&mockPasteStorageGateway{},
	)

	_, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"})

	if err == nil {
		t.Fatal("expected error when paste is not found, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.NotFound {
		t.Errorf("expected NotFound, got %d", ucErr.Code)
	}
}

func TestGetPaste_WhenPasteIsExpired_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newExpiredPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890")},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{},
	)

	_, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"})

	if err == nil {
		t.Fatal("expected error for expired paste, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.NotFound {
		t.Errorf("expected NotFound, got %d", ucErr.Code)
	}
}

func TestGetPaste_WhenPrivatePasteAccessedByNonOwner_ThenShouldReturnError(t *testing.T) {
	ownerID := "b2c3d4e5-f6a7-8901-bcde-f12345678901"
	otherUserID := "c3d4e5f6-a7b8-9012-cdef-123456789012"
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPrivatePaste("aB3x9Z1q", ownerID)},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{},
	)

	_, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: otherUserID})

	if err == nil {
		t.Fatal("expected error for private paste accessed by non-owner, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Unauthorized {
		t.Errorf("expected Unauthorized, got %d", ucErr.Code)
	}
}

func TestGetPaste_WhenPasswordRequiredAndNotProvided_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPasswordPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "Secret@123")},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{},
	)

	_, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890", Password: nil})

	if err == nil {
		t.Fatal("expected error when password not provided, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Unauthorized {
		t.Errorf("expected Unauthorized, got %d", ucErr.Code)
	}
}

func TestGetPaste_WhenWrongPasswordProvided_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPasswordPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "Secret@123")},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{},
	)

	wrong := "WrongPass!"
	_, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890", Password: &wrong})

	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Unauthorized {
		t.Errorf("expected Unauthorized, got %d", ucErr.Code)
	}
}

func TestGetPaste_WhenSignedDownloadUrlFails_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPublicPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890")},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{downloadErr: errors.New("storage error")},
	)

	_, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"})

	if err == nil {
		t.Fatal("expected error when signed download url fails, got nil")
	}
	if err.Error() != "storage error" {
		t.Errorf("expected %q, got %q", "storage error", err.Error())
	}
}

func TestGetPaste_WhenPublicPaste_ThenShouldReturnPasteAndDownloadUrl(t *testing.T) {
	expectedUrl := "https://s3.amazonaws.com/bucket/paste/final/aB3x9Z1q.txt?X-Amz-Signature=abc"
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPublicPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890")},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{downloadUrl: expectedUrl},
	)

	output, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.DownloadUrl != expectedUrl {
		t.Errorf("expected download_url %q, got %q", expectedUrl, output.DownloadUrl)
	}
	if output.Paste.Code != "aB3x9Z1q" {
		t.Errorf("expected code %q, got %q", "aB3x9Z1q", output.Paste.Code)
	}
}

func TestGetPaste_WhenPrivatePasteAccessedByOwner_ThenShouldReturnPaste(t *testing.T) {
	ownerID := "b2c3d4e5-f6a7-8901-bcde-f12345678901"
	expectedUrl := "https://s3.amazonaws.com/bucket/paste/final/aB3x9Z1q.txt?X-Amz-Signature=abc"
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPrivatePaste("aB3x9Z1q", ownerID)},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{downloadUrl: expectedUrl},
	)

	output, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: ownerID})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.DownloadUrl != expectedUrl {
		t.Errorf("expected download_url %q, got %q", expectedUrl, output.DownloadUrl)
	}
}

func TestGetPaste_WhenCorrectPasswordProvided_ThenShouldReturnPaste(t *testing.T) {
	password := "Secret@123"
	expectedUrl := "https://s3.amazonaws.com/bucket/paste/final/aB3x9Z1q.txt?X-Amz-Signature=abc"
	uc := NewGetPasteUseCase(
		newGetUow(
			&mockPasteRepository{existing: newPasswordPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", password)},
			&mockPasteUrlRepository{pasteUrl: validPasteUrlForGet},
		),
		&mockPasteStorageGateway{downloadUrl: expectedUrl},
	)

	output, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890", Password: &password})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.DownloadUrl != expectedUrl {
		t.Errorf("expected download_url %q, got %q", expectedUrl, output.DownloadUrl)
	}
}

func TestGetPaste_WhenBurnAfterRead_ThenShouldReturnDownloadUrlAndDeletePaste(t *testing.T) {
	expectedUrl := "https://s3.amazonaws.com/bucket/paste/final/aB3x9Z1q.txt?X-Amz-Signature=abc"
	pasteRepo := &mockPasteRepository{existing: newBurnAfterReadPaste("aB3x9Z1q", "a1b2c3d4-e5f6-7890-abcd-ef1234567890")}
	uc := NewGetPasteUseCase(
		newGetUow(pasteRepo, &mockPasteUrlRepository{pasteUrl: validPasteUrlForGet}),
		&mockPasteStorageGateway{downloadUrl: expectedUrl},
	)

	output, err := uc.Execute(GetPasteInput{Code: "aB3x9Z1q", UserID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.DownloadUrl != expectedUrl {
		t.Errorf("expected download_url %q, got %q", expectedUrl, output.DownloadUrl)
	}
}
