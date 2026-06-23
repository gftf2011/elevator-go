package usecase

import (
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	"paste-bin-go/src/user/domain"
	userGateways "paste-bin-go/src/user/domain/gateways"
)

type SignInInput struct {
	Email    string
	Password string
}

type SignInOutput struct {
	Token string
}

type SignInUseCase struct {
	uow          sharedPorts.UnitOfWork
	tokenGateway userGateways.TokenGateway
}

func NewSignInUseCase(
	uow sharedPorts.UnitOfWork,
	tokenGateway userGateways.TokenGateway,
) *SignInUseCase {
	return &SignInUseCase{
		uow:          uow,
		tokenGateway: tokenGateway,
	}
}

func (uc *SignInUseCase) Execute(input SignInInput) (*SignInOutput, error) {
	var user *domain.User

	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
		existing, err := uow.UserRepository().FindByEmail(input.Email)
		if err != nil {
			return err
		}
		if existing == nil {
			return sharedErrors.New(sharedErrors.Unauthorized, "invalid credentials")
		}

		if !existing.VerifyPassword(input.Password) {
			return sharedErrors.New(sharedErrors.Unauthorized, "invalid credentials")
		}

		user = existing
		return nil
	}); err != nil {
		return nil, err
	}

	token, err := uc.tokenGateway.Generate(user)
	if err != nil {
		return nil, err
	}

	return &SignInOutput{Token: token}, nil
}
