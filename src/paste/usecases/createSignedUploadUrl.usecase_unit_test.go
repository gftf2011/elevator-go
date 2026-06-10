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

func (m *mockPasteStorageGateway) GetSignedUploadUrl(id string, expiration time.Duration) (string, string, error) {
	return m.signedUrl, m.objectUrl, m.err
}

func (m *mockPasteStorageGateway) UpdateObjectTags(_ string, _ pasteEnums.EXPIRATION_TYPE) error {
	return m.err
}

func newUow(pasteUrlRepo *mockPasteUrlRepository) *mockPasteUnitOfWork {
	return &mockPasteUnitOfWork{pasteRepo: &mockPasteRepository{}, pasteUrlRepo: pasteUrlRepo}
}

func TestCreateSignedUploadUrl_WhenUserIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreateSignedUploadUrlUseCase(
		newUow(&mockPasteUrlRepository{pasteUrl: validPasteUrl}),
		&mockUserRepository{err: errors.New("not found")},
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{},
	)

	_, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration: 15 * time.Minute,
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
		newUow(&mockPasteUrlRepository{}),
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{err: errors.New("storage error")},
	)

	_, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration: 15 * time.Minute,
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
		newUow(&mockPasteUrlRepository{saveErr: errors.New("repository error")}),
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{
			signedUrl: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt?X-Amz-Signature=abc",
			objectUrl: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
		},
	)

	_, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration: 15 * time.Minute,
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
		newUow(&mockPasteUrlRepository{}),
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		gateway,
		storage,
	)

	output, err := uc.Execute(CreateSignedUploadUrlInput{
		UserID:     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Expiration: 15 * time.Minute,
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

var _ pasteRepositories.PasteUrlRepository = (*mockPasteUrlRepository)(nil)
