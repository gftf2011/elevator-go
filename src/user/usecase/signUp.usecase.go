package usecase

import (
	"paste-bin-go/src/user/domain"
	userGateways "paste-bin-go/src/user/domain/gateways"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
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
	uow          sharedPorts.UnitOfWork
	tokenGateway userGateways.TokenGateway
}

func NewSignUpUseCase(
	uow sharedPorts.UnitOfWork,
	tokenGateway userGateways.TokenGateway,
) *SignUpUseCase {
	return &SignUpUseCase{
		uow:          uow,
		tokenGateway: tokenGateway,
	}
}

func (uc *SignUpUseCase) Execute(input SignUpInput) (*SignUpOutput, error) {
	var user *domain.User

	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
		existing, err := uow.UserRepository().FindByEmail(input.Email)
		if err != nil {
			return err
		}
		if existing != nil {
			return sharedErrors.New(sharedErrors.Conflict, "email already in use")
		}

		u, err := domain.User{}.New(input.Nickname, input.Email, input.Password)
		if err != nil {
			return err
		}

		if err := uow.UserRepository().Save(u); err != nil {
			return err
		}

		user = u
		return nil
	}); err != nil {
		return nil, err
	}

	token, err := uc.tokenGateway.Generate(user)
	if err != nil {
		return nil, err
	}

	return &SignUpOutput{Token: token}, nil
}
