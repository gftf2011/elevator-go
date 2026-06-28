package usecases

import (
	"errors"
	"testing"
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
)

type mockPasteGateway struct {
	id             string
	counter        *string
	saveIdsErr     error
	getCounterErr  error
	saveCounterErr error
}

func (m *mockPasteGateway) GetId() string                { return m.id }
func (m *mockPasteGateway) SaveIds(_ []string) error     { return m.saveIdsErr }
func (m *mockPasteGateway) GetCounter() (*string, error) { return m.counter, m.getCounterErr }
func (m *mockPasteGateway) SaveCounter(_ string) error   { return m.saveCounterErr }

type mockPasteStorageGateway struct {
	uploadUrl      string
	uploadFields   map[string]string
	objectUrl      string
	err            error
	objectNotFound bool
	existsErr      error
	cloneUrl       string
	cloneErr       error
}

func (m *mockPasteStorageGateway) Upload(_ string, _ string) (string, error) { return "", nil }
func (m *mockPasteStorageGateway) GetSignedUploadUrl(_ string, _ time.Duration) (string, map[string]string, string, error) {
	return m.uploadUrl, m.uploadFields, m.objectUrl, m.err
}
func (m *mockPasteStorageGateway) UpdateObjectTags(_ string, _ pasteEnums.EXPIRATION_TYPE) error {
	return m.err
}
func (m *mockPasteStorageGateway) ObjectExists(_ string) (bool, error) {
	return !m.objectNotFound, m.existsErr
}
func (m *mockPasteStorageGateway) CloneObject(_ string, _ string) (string, error) {
	return m.cloneUrl, m.cloneErr
}
func (m *mockPasteStorageGateway) DeleteObject(_ string) error { return nil }

func newUow(userRepo *mockUserRepository, pasteUrlRepo *mockPasteUrlRepository) *mockUnitOfWork {
	return &mockUnitOfWork{userRepo: userRepo, pasteRepo: &mockPasteRepository{}, pasteUrlRepo: pasteUrlRepo}
}

func TestCreateSignedUploadUrl_WhenUserIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreateSignedUploadUrlUseCase(
		newUow(&mockUserRepository{user: nil}, &mockPasteUrlRepository{}),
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
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.NotFound {
		t.Errorf("expected error code NotFound, got %d", ucErr.Code)
	}
}

func TestCreateSignedUploadUrl_WhenStorageGatewayFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreateSignedUploadUrlUseCase(
		newUow(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{}),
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
		newUow(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{saveErr: errors.New("repository error")}),
		&mockPasteGateway{id: "aB3x9Z1q"},
		&mockPasteStorageGateway{
			uploadUrl:    "https://bucket.s3.us-east-1.amazonaws.com/paste-bucket",
			uploadFields: map[string]string{"key": "paste/123_aB3x9Z1q.txt"},
			objectUrl:    "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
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
		uploadUrl:    "https://bucket.s3.us-east-1.amazonaws.com/paste-bucket",
		uploadFields: map[string]string{"key": "paste/123_aB3x9Z1q.txt", "Content-Type": "text/plain"},
		objectUrl:    "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
	}

	uc := NewCreateSignedUploadUrlUseCase(
		newUow(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{}),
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
	if output.UploadUrl != storage.uploadUrl {
		t.Errorf("expected UploadUrl %q, got %q", storage.uploadUrl, output.UploadUrl)
	}
	if len(output.UploadFields) != len(storage.uploadFields) {
		t.Errorf("expected %d upload fields, got %d", len(storage.uploadFields), len(output.UploadFields))
	}
}

var _ pasteRepositories.PasteUrlRepository = (*mockPasteUrlRepository)(nil)
