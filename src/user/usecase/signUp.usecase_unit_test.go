package usecase

import (
	"errors"
	"testing"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userDomain "paste-bin-go/src/user/domain"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type mockUserRepository struct {
	existing *userDomain.User
	findErr  error
	saveErr  error
}

func (m *mockUserRepository) Save(_ *userDomain.User) error                  { return m.saveErr }
func (m *mockUserRepository) FindById(_ string) (*userDomain.User, error)    { return nil, nil }
func (m *mockUserRepository) FindByEmail(_ string) (*userDomain.User, error) { return m.existing, m.findErr }

type mockTokenGateway struct {
	token string
	err   error
}

func (m *mockTokenGateway) Generate(_ *userDomain.User) (string, error) { return m.token, m.err }

type mockUnitOfWork struct {
	userRepo *mockUserRepository
}

func (m *mockUnitOfWork) PasteRepository() pasteRepositories.PasteRepository    { return nil }
func (m *mockUnitOfWork) PasteUrlRepository() pasteRepositories.PasteUrlRepository { return nil }
func (m *mockUnitOfWork) UserRepository() userRepositories.UserRepository        { return m.userRepo }
func (m *mockUnitOfWork) Do(fn func(sharedPorts.UnitOfWork) error) error         { return fn(m) }

const (
	validNickname = "johndoe"
	validEmail    = "john@example.com"
	validPassword = "Secret@123"
)

func TestSignUp_WhenEmailAlreadyInUse_ThenShouldReturnError(t *testing.T) {
	existing := &userDomain.User{ID: "some-id", Nickname: "johndoe", Email: validEmail}

	uc := NewSignUpUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{existing: existing}},
		&mockTokenGateway{},
	)

	_, err := uc.Execute(SignUpInput{
		Nickname: validNickname,
		Email:    validEmail,
		Password: validPassword,
	})

	if err == nil {
		t.Fatal("expected error when email already in use, got nil")
	}
	if err.Error() != "email already in use" {
		t.Errorf("expected error %q, got %q", "email already in use", err.Error())
	}
}

func TestSignUp_WhenUserIsInvalid_ThenShouldReturnError(t *testing.T) {
	cases := []struct {
		name     string
		nickname string
		email    string
		password string
	}{
		{"invalid nickname", "jo", validEmail, validPassword},
		{"invalid email", validNickname, "notanemail", validPassword},
		{"invalid password", validNickname, validEmail, "weak"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewSignUpUseCase(
				&mockUnitOfWork{userRepo: &mockUserRepository{}},
				&mockTokenGateway{},
			)

			_, err := uc.Execute(SignUpInput{
				Nickname: tc.nickname,
				Email:    tc.email,
				Password: tc.password,
			})

			if err == nil {
				t.Fatalf("expected validation error for %q, got nil", tc.name)
			}
		})
	}
}

func TestSignUp_WhenRepositorySaveFails_ThenShouldReturnError(t *testing.T) {
	uc := NewSignUpUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{saveErr: errors.New("database error")}},
		&mockTokenGateway{},
	)

	_, err := uc.Execute(SignUpInput{
		Nickname: validNickname,
		Email:    validEmail,
		Password: validPassword,
	})

	if err == nil {
		t.Fatal("expected error when repository save fails, got nil")
	}
	if err.Error() != "database error" {
		t.Errorf("expected error %q, got %q", "database error", err.Error())
	}
}

func TestSignUp_WhenTokenGenerationFails_ThenShouldReturnError(t *testing.T) {
	uc := NewSignUpUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{}},
		&mockTokenGateway{err: errors.New("token error")},
	)

	_, err := uc.Execute(SignUpInput{
		Nickname: validNickname,
		Email:    validEmail,
		Password: validPassword,
	})

	if err == nil {
		t.Fatal("expected error when token generation fails, got nil")
	}
	if err.Error() != "token error" {
		t.Errorf("expected error %q, got %q", "token error", err.Error())
	}
}

func TestSignUp_WhenSuccessful_ThenShouldReturnToken(t *testing.T) {
	uc := NewSignUpUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{}},
		&mockTokenGateway{token: "jwt.token.here"},
	)

	output, err := uc.Execute(SignUpInput{
		Nickname: validNickname,
		Email:    validEmail,
		Password: validPassword,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Token != "jwt.token.here" {
		t.Errorf("expected token %q, got %q", "jwt.token.here", output.Token)
	}
}