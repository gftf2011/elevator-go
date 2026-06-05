package usecases

import (
	"errors"
	"testing"
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	userDomain "paste-bin-go/src/user/domain"
)

type mockPasteGateway struct {
	id string
}

func (m *mockPasteGateway) GetId() string {
	return m.id
}

type mockPasteStorageGateway struct {
	signedUrl string
	objectUrl string
	err       error
}

func (m *mockPasteStorageGateway) Upload(id string, text string) (string, error) {
	return "", nil
}

func (m *mockPasteStorageGateway) GetSignedUploadUrl(id string, expiration time.Duration, expirationType pasteEnums.EXPIRATION_TYPE) (string, string, error) {
	return m.signedUrl, m.objectUrl, m.err
}

type mockPasteUrlRepository struct {
	err error
}

func (m *mockPasteUrlRepository) Save(_ pasteRepositories.PasteUrl) error {
	return m.err
}

func TestCreateSignedUploadUrl_WhenUserIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreateSignedUploadUrlUseCase(
		&mockUserRepository{err: errors.New("not found")},
		&mockPasteUrlRepository{},
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{},
	)

	_, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration:     15 * time.Minute,
		ExpirationType: pasteEnums.NEVER,
	})

	if err == nil {
		t.Fatal("expected error when user is not found, got nil")
	}
	if err.Error() != "user not found" {
		t.Errorf("expected error %q, got %q", "user not found", err.Error())
	}
}

func TestCreateSignedUploadUrl_WhenStorageGatewayFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreateSignedUploadUrlUseCase(
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockPasteUrlRepository{},
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{err: errors.New("storage error")},
	)

	_, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration:     15 * time.Minute,
		ExpirationType: pasteEnums.ONE_DAY,
	})

	if err == nil {
		t.Fatal("expected error when storage gateway fails, got nil")
	}
	if err.Error() != "storage error" {
		t.Errorf("expected error %q, got %q", "storage error", err.Error())
	}
}

func TestCreateSignedUploadUrl_WhenPasteUrlRepositoryFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreateSignedUploadUrlUseCase(
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockPasteUrlRepository{err: errors.New("repository error")},
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{
			signedUrl: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt?X-Amz-Signature=abc",
			objectUrl: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
		},
	)

	_, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration:     15 * time.Minute,
		ExpirationType: pasteEnums.ONE_DAY,
	})

	if err == nil {
		t.Fatal("expected error when paste url repository fails, got nil")
	}
	if err.Error() != "repository error" {
		t.Errorf("expected error %q, got %q", "repository error", err.Error())
	}
}

func TestCreateSignedUploadUrl_WhenSuccessful_ThenShouldReturnOutput(t *testing.T) {
	gateway := &mockPasteGateway{id: "aB3x9Z1q"}
	storage := &mockPasteStorageGateway{
		signedUrl: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt?X-Amz-Signature=abc",
		objectUrl: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
	}

	uc := NewCreateSignedUploadUrlUseCase(
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockPasteUrlRepository{},
		gateway,
		storage,
	)

	output, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration:     15 * time.Minute,
		ExpirationType: pasteEnums.ONE_DAY,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Code != gateway.id {
		t.Errorf("expected Code %q, got %q", gateway.id, output.Code)
	}
	if output.SignedUrl != storage.signedUrl {
		t.Errorf("expected SignedUrl %q, got %q", storage.signedUrl, output.SignedUrl)
	}
}
