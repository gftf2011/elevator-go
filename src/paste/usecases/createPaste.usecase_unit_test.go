package usecases

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	userDomain "paste-bin-go/src/user/domain"
)

type mockUserRepository struct {
	user *userDomain.User
	err  error
}

func (m *mockUserRepository) FindById(id string) (*userDomain.User, error) {
	return m.user, m.err
}

type mockMediator struct{}

func (m *mockMediator) Subscribe(_ string, _ sharedEvents.EventHandler) {}
func (m *mockMediator) Publish(_ sharedEvents.Event)                    {}

type mockPasteRepository struct {
	err error
}

func (m *mockPasteRepository) Save(paste *pasteDomain.Paste) error {
	return m.err
}

func (m *mockPasteRepository) FindByCode(code string) (*pasteDomain.Paste, error) {
	return nil, nil
}

func TestCreatePaste_WhenUserIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		&mockPasteRepository{},
		&mockUserRepository{err: errors.New("not found")},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ObjectUrl:      "pastes/aB3x9Z1q.txt",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error when user is not found, got nil")
	}
	if err.Error() != "user not found" {
		t.Errorf("expected error %q, got %q", "user not found", err.Error())
	}
}

func TestCreatePaste_WhenPasteIsInvalid_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		&mockPasteRepository{},
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockMediator{},
	)

	emptyTitle := ""
	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:          &emptyTitle,
		ObjectUrl:      "pastes/aB3x9Z1q.txt",
		ExpirationType: pasteEnums.NEVER,
		Exposure:       pasteDomain.PUBLIC,
	})

	if err == nil {
		t.Fatal("expected error for invalid paste, got nil")
	}
}

func TestCreatePaste_WhenRepositorySaveFails_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		&mockPasteRepository{err: errors.New("database error")},
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockMediator{},
	)

	_, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ObjectUrl:      "pastes/aB3x9Z1q.txt",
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

func TestCreatePaste_WhenCreatedWithFullParameters_ThenShouldReturnCreatedPaste(t *testing.T) {
	title := "My Paste"
	folder := "my-folder"
	password := "Secret@123"
	tags := []string{"go", "test"}
	code := "aB3x9Z1q"
	objectUrl := "pastes/aB3x9Z1q.txt"

	uc := NewCreatePasteUseCase(
		&mockPasteRepository{},
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockMediator{},
	)

	input := CreatePasteInput{
		Code:           code,
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:          &title,
		ObjectUrl:      objectUrl,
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
	if output.Paste.BucketPath != objectUrl {
		t.Errorf("expected BucketPath %q, got %q", objectUrl, output.Paste.BucketPath)
	}
	if output.Paste.ExpirationType != pasteEnums.NEVER {
		t.Errorf("expected ExpirationType %v, got %v", pasteEnums.NEVER, output.Paste.ExpirationType)
	}
	if output.Paste.Exposure != pasteDomain.PUBLIC {
		t.Errorf("expected Exposure %v, got %v", pasteDomain.PUBLIC, output.Paste.Exposure)
	}
	if output.Paste.Folder == nil || *output.Paste.Folder != folder {
		t.Errorf("expected Folder %q, got %v", folder, output.Paste.Folder)
	}
	if output.Paste.Password == nil {
		t.Error("expected Password to be set, got nil")
	}
	if output.Paste.Salt == nil {
		t.Error("expected Salt to be set, got nil")
	}
	if output.Paste.Tags == nil || len(*output.Paste.Tags) != 2 {
		t.Errorf("expected 2 tags, got %v", output.Paste.Tags)
	}
}

func TestCreatePaste_WhenCreatedWithMinimalParameters_ThenShouldReturnCreatedPaste(t *testing.T) {
	uc := NewCreatePasteUseCase(
		&mockPasteRepository{},
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		&mockMediator{},
	)

	output, err := uc.Execute(CreatePasteInput{
		Code:           "aB3x9Z1q",
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		ObjectUrl:      "pastes/aB3x9Z1q.txt",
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
