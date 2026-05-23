package usecases

import (
	"errors"
	"testing"
	"time"

	pasteDomain "paste-bin-go/src/paste/domain"
	userDomain "paste-bin-go/src/user/domain"
)

type mockUserRepository struct {
	user *userDomain.User
	err  error
}

func (m *mockUserRepository) FindById(id string) (*userDomain.User, error) {
	return m.user, m.err
}

type mockPasteGateway struct {
	id string
}

func (m *mockPasteGateway) GetId() string {
	return m.id
}

type mockPasteRepository struct {
	err error
}

func (m *mockPasteRepository) Save(paste *pasteDomain.Paste) error {
	return m.err
}

func TestCreatePaste_WhenUserIsNotFound_ThenShouldReturnError(t *testing.T) {
	uc := NewCreatePasteUseCase(
		&mockPasteRepository{},
		&mockUserRepository{err: errors.New("not found")},
		&mockPasteGateway{id: "aB3x9Z1q"},
	)

	_, err := uc.Execute(CreatePasteInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Text:           "Hello, World!",
		ExpirationType: pasteDomain.NEVER,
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
		&mockPasteGateway{id: "aB3x9Z1q"},
	)

	_, err := uc.Execute(CreatePasteInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Text:           "",
		ExpirationType: pasteDomain.NEVER,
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
		&mockPasteGateway{id: "aB3x9Z1q"},
	)

	_, err := uc.Execute(CreatePasteInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Text:           "Hello, World!",
		ExpirationType: pasteDomain.NEVER,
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
	password := "secret"
	tags := []string{"go", "test"}

	idGateway := &mockPasteGateway{id: "aB3x9Z1q"}
	uc := NewCreatePasteUseCase(
		&mockPasteRepository{},
		&mockUserRepository{user: &userDomain.User{
			ID:        "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Nickname:  "john",
			Email:     "john@example.com",
			CreatedAt: time.Now(),
		}},
		idGateway,
	)

	input := CreatePasteInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:          &title,
		Text:           "Hello, World!",
		ExpirationType: pasteDomain.NEVER,
		Exposure:       pasteDomain.PUBLIC,
		Folder:         &folder,
		Password:       &password,
		Tags:           &tags,
	}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Paste.ID != idGateway.id {
		t.Errorf("expected ID %q, got %q", idGateway.id, output.Paste.ID)
	}
	if output.Paste.UserId != input.UserID {
		t.Errorf("expected UserId %q, got %q", input.UserID, output.Paste.UserId)
	}
	if output.Paste.Title == nil || *output.Paste.Title != title {
		t.Errorf("expected Title %q, got %v", title, output.Paste.Title)
	}
	if output.Paste.Text != input.Text {
		t.Errorf("expected Text %q, got %q", input.Text, output.Paste.Text)
	}
	if output.Paste.ExpirationType != pasteDomain.NEVER {
		t.Errorf("expected ExpirationType %v, got %v", pasteDomain.NEVER, output.Paste.ExpirationType)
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
		&mockPasteGateway{id: "aB3x9Z1q"},
	)

	output, err := uc.Execute(CreatePasteInput{
		UserID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Text:           "Hello, World!",
		ExpirationType: pasteDomain.NEVER,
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
