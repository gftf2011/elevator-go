package usecase

import (
	"errors"

	"paste-bin-go/src/user/domain"
	userGateways "paste-bin-go/src/user/domain/gateways"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type SignUpInput struct {
	Nickname string
	Email    string
	Password string
}

type SignUpOutput struct {
	Token string
}

type SignUpUseCase struct {
	userRepository userRepositories.UserRepository
	tokenGateway   userGateways.TokenGateway
}

func NewSignUpUseCase(
	userRepository userRepositories.UserRepository,
	tokenGateway userGateways.TokenGateway,
) *SignUpUseCase {
	return &SignUpUseCase{
		userRepository: userRepository,
		tokenGateway:   tokenGateway,
	}
}

func (uc *SignUpUseCase) Execute(input SignUpInput) (*SignUpOutput, error) {
	existing, err := uc.userRepository.FindByEmail(input.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already in use")
	}

	user, err := domain.User{}.New(input.Nickname, input.Email, input.Password)
	if err != nil {
		return nil, err
	}

	if err := uc.userRepository.Save(user); err != nil {
		return nil, err
	}

	token, err := uc.tokenGateway.Generate(user)
	if err != nil {
		return nil, err
	}

	return &SignUpOutput{Token: token}, nil
}
