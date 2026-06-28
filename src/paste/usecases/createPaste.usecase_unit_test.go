package usecases

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userDomain "paste-bin-go/src/user/domain"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type mockUserRepository struct {
	user *userDomain.User
	err  error
}

func (m *mockUserRepository) Save(_ *userDomain.User) error                    { return nil }
func (m *mockUserRepository) FindById(_ string) (*userDomain.User, error)      { return m.user, m.err }
func (m *mockUserRepository) FindByEmail(_ string) (*userDomain.User, error)   { return nil, nil }

type mockMediator struct{}

func (m *mockMediator) Subscribe(_ string, _ sharedEvents.EventHandler) {}
func (m *mockMediator) Publish(_ sharedEvents.Event)                    {}

type mockPasteRepository struct {
	existing *pasteDomain.Paste
	findErr  error
	err      error
}

func (m *mockPasteRepository) Save(_ *pasteDomain.Paste) error                 { return m.err }
func (m *mockPasteRepository) FindByCode(_ string) (*pasteDomain.Paste, error) { return m.existing, m.findErr }
func (m *mockPasteRepository) DeleteByCode(_ string) error                     { return m.err }

type mockPasteUrlRepository struct {
	pasteUrl      *pasteRepositories.PasteUrl
	saveErr       error
	findErr       error
	updatePathErr error
}

func (m *mockPasteUrlRepository) Save(_ pasteRepositories.PasteUrl) error { return m.saveErr }
func (m *mockPasteUrlRepository) FindByCode(_ string) (*pasteRepositories.PasteUrl, error) {
	return m.pasteUrl, m.findErr
}
func (m *mockPasteUrlRepository) UpdateBucketPath(_ string, _ string) error {
	return m.updatePathErr
}
func (m *mockPasteUrlRepository) DeleteOrphanedBefore(_ time.Time) (int64, error) { return 0, nil }

type mockUnitOfWork struct {
	pasteRepo    *mockPasteRepository
	pasteUrlRepo *mockPasteUrlRepository
	userRepo     *mockUserRepository
}

func (m *mockUnitOfWork) PasteRepository() pasteRepositories.PasteRepository    { return m.pasteRepo }
func (m *mockUnitOfWork) PasteUrlRepository() pasteRepositories.PasteUrlRepository { return m.pasteUrlRepo }
func (m *mockUnitOfWork) UserRepository() userRepositories.UserRepository        { return m.userRepo }
func (m *mockUnitOfWork) Do(fn func(sharedPorts.UnitOfWork) error) error         { return fn(m) }

var validPasteUrl = &pasteRepositories.PasteUrl{
	ID:         uuid.MustParse("00000000-0000-0000-0000-000000000001"),
	Code:       "aB3x9Z1q",
	BucketPath: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
	UserID:     "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
}

var validUser = &userDomain.User{
	ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
	Nickname:  "john",
	Email:     "john@example.com",
	CreatedAt: time.Now(),
}

func newUowWith(userRepo *mockUserRepository, pasteUrlRepo *mockPasteUrlRepository, pasteRepo *mockPasteRepository) *mockUnitOfWork {
	return &mockUnitOfWork{userRepo: userRepo, pasteUrlRepo: pasteUrlRepo, pasteRepo: pasteRepo}
}

func TestCreatePaste_WhenUserIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: nil}, &mockPasteUrlRepository{}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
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

func TestCreatePaste_WhenPasteUrlIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: nil}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when paste url is not found, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.NotFound {
		t.Errorf("expected error code NotFound, got %d", ucErr.Code)
	}
}

func TestCreatePaste_WhenCodeAlreadyExists_ThenShouldReturnConflictError(t *testing.T) {
	existingPaste, _ := pasteDomain.Paste{}.New(
		"aB3x9Z1q",
		"a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		nil, nil, pasteDomain.PUBLIC, nil, nil, nil,
	)
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{existing: existingPaste}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when paste code already exists, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Conflict {
		t.Errorf("expected error code Conflict, got %d", ucErr.Code)
	}
}

func TestCreatePaste_WhenPasteIsInvalid_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	emptyTitle := ""
	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:          &emptyTitle,
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error for invalid paste, got nil")
	}
}

func TestCreatePaste_WhenRepositorySaveFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{err: errors.New("database error")}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when repository save fails, got nil")
	}
	if err.Error() != "database error" {
		t.Errorf("expected error %q, got %q", "database error", err.Error())
	}
}

func TestCreatePaste_WhenCodeBelongsToDifferentUser_ThenShouldReturnError(t *testing.T) {
	otherUserPasteUrl := &pasteRepositories.PasteUrl{
		ID:         uuid.MustParse("00000000-0000-0000-0000-000000000002"),
		Code:       "aB3x9Z1q",
		BucketPath: "https://bucket.s3.us-east-1.amazonaws.com/paste/123_aB3x9Z1q.txt",
		UserID:     "different-user-id",
	}
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: otherUserPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when code belongs to different user, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Unauthorized {
		t.Errorf("expected error code Unauthorized, got %d", ucErr.Code)
	}
}

func TestCreatePaste_WhenObjectDoesNotExist_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{objectNotFound: true},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when object does not exist, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.NotFound {
		t.Errorf("expected error code NotFound, got %d", ucErr.Code)
	}
}

func TestCreatePaste_WhenCloneObjectFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{cloneErr: errors.New("clone error")},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when clone fails, got nil")
	}
	if err.Error() != "clone error" {
		t.Errorf("expected error %q, got %q", "clone error", err.Error())
	}
}

func TestCreatePaste_WhenUpdateBucketPathFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl, updatePathErr: errors.New("path update error")}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when UpdateBucketPath fails, got nil")
	}
	if err.Error() != "path update error" {
		t.Errorf("expected error %q, got %q", "path update error", err.Error())
	}
}

func TestCreatePaste_WhenUpdateObjectTagsFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{err: errors.New("tagging error")},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when UpdateObjectTags fails, got nil")
	}
	if err.Error() != "tagging error" {
		t.Errorf("expected error %q, got %q", "tagging error", err.Error())
	}
}

func TestCreatePaste_WhenCreatedWithFullParameters_ThenShouldReturnCreatedPaste(t *testing.T) {
	title := "My Paste"
	folder := "my-folder"
	password := "Secret@123"
	tags := []string{"go", "test"}
	code := "aB3x9Z1q"

	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	input := CreatePasteInput{
		Code:           code,
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:          &title,
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
		Folder:         &folder,
		Password:       &password,
		Tags:           &tags,
	}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Paste.ID == uuid.Nil {
		t.Error("expected ID to be a non-nil UUID")
	}
	if output.Paste.Code != code {
		t.Errorf("expected Code %q, got %q", code, output.Paste.Code)
	}
	if output.Paste.UserId != input.UserID {
		t.Errorf("expected UserId %q, got %q", input.UserID, output.Paste.UserId)
	}
	if output.Paste.Title == nil || *output.Paste.Title != title {
		t.Errorf("expected Title %q, got %v", title, output.Paste.Title)
	}
	if output.Paste.Folder == nil || *output.Paste.Folder != folder {
		t.Errorf("expected Folder %q, got %v", folder, output.Paste.Folder)
	}
	if output.Paste.Password == nil {
		t.Error("expected Password to be set, got nil")
	}
	if output.Paste.Tags == nil || len(*output.Paste.Tags) != 2 {
		t.Errorf("expected 2 tags, got %v", output.Paste.Tags)
	}
}

func TestCreatePaste_WhenCreatedWithMinimalParameters_ThenShouldReturnCreatedPaste(t *testing.T) {
	uc := NewCreatePasteUseCase(
		newUowWith(&mockUserRepository{user: validUser}, &mockPasteUrlRepository{pasteUrl: validPasteUrl}, &mockPasteRepository{}),
		&mockPasteStorageGateway{},
		&mockMediator{},
	)

	output, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Paste.Title == nil || *output.Paste.Title != "UNTITLED" {
		t.Errorf("expected default Title %q, got %v", "UNTITLED", output.Paste.Title)
	}
	if output.Paste.Folder != nil {
		t.Errorf("expected Folder nil, got %v", output.Paste.Folder)
	}
	if output.Paste.Password != nil {
		t.Errorf("expected Password nil, got %v", output.Paste.Password)
	}
	if output.Paste.Tags != nil {
		t.Errorf("expected Tags nil, got %v", output.Paste.Tags)
	}
}
