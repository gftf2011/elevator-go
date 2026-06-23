package usecase

import (
	"errors"
	"testing"

	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	userDomain "paste-bin-go/src/user/domain"
)

func createValidUser() *userDomain.User {
	user, _ := userDomain.User{}.New("johndoe", "john@example.com", "Secret@123")
	return user
}

func TestSignIn_WhenEmailNotRegistered_ThenShouldReturnError(t *testing.T) {
	uc := NewSignInUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{}},
		&mockTokenGateway{},
	)

	_, err := uc.Execute(SignInInput{
		Email:    "unknown@example.com",
		Password: "Secret@123",
	})

	if err == nil {
		t.Fatal("expected error when email not registered, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Unauthorized {
		t.Errorf("expected error code Unauthorized, got %d", ucErr.Code)
	}
}

func TestSignIn_WhenPasswordIsWrong_ThenShouldReturnError(t *testing.T) {
	user := createValidUser()

	uc := NewSignInUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{existing: user}},
		&mockTokenGateway{},
	)

	_, err := uc.Execute(SignInInput{
		Email:    user.Email,
		Password: "WrongPassword@123",
	})

	if err == nil {
		t.Fatal("expected error when password is wrong, got nil")
	}
	var ucErr *sharedErrors.UseCaseError
	if !errors.As(err, &ucErr) {
		t.Fatalf("expected UseCaseError, got %T", err)
	}
	if ucErr.Code != sharedErrors.Unauthorized {
		t.Errorf("expected error code Unauthorized, got %d", ucErr.Code)
	}
}

func TestSignIn_WhenRepositoryFindFails_ThenShouldReturnError(t *testing.T) {
	uc := NewSignInUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{findErr: errors.New("database error")}},
		&mockTokenGateway{},
	)

	_, err := uc.Execute(SignInInput{
		Email:    "john@example.com",
		Password: "Secret@123",
	})

	if err == nil {
		t.Fatal("expected error when repository fails, got nil")
	}
	if err.Error() != "database error" {
		t.Errorf("expected error %q, got %q", "database error", err.Error())
	}
}

func TestSignIn_WhenTokenGenerationFails_ThenShouldReturnError(t *testing.T) {
	user := createValidUser()

	uc := NewSignInUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{existing: user}},
		&mockTokenGateway{err: errors.New("token error")},
	)

	_, err := uc.Execute(SignInInput{
		Email:    user.Email,
		Password: "Secret@123",
	})

	if err == nil {
		t.Fatal("expected error when token generation fails, got nil")
	}
	if err.Error() != "token error" {
		t.Errorf("expected error %q, got %q", "token error", err.Error())
	}
}

func TestSignIn_WhenSuccessful_ThenShouldReturnToken(t *testing.T) {
	user := createValidUser()

	uc := NewSignInUseCase(
		&mockUnitOfWork{userRepo: &mockUserRepository{existing: user}},
		&mockTokenGateway{token: "jwt.token.here"},
	)

	output, err := uc.Execute(SignInInput{
		Email:    user.Email,
		Password: "Secret@123",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Token != "jwt.token.here" {
		t.Errorf("expected token %q, got %q", "jwt.token.here", output.Token)
	}
}
