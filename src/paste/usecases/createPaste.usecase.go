package usecases

import (
	"errors"

	"paste-bin-go/src/paste/domain"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreatePasteInput struct {
	UserID         string
	Title          *string
	Text           string
	ExpirationType domain.EXPIRATION_TYPE
	Exposure       domain.EXPOSURE
	Folder         *string
	Password       *string
	Tags           *[]string
}

type CreatePasteOutput struct {
	Paste *domain.Paste
}

type CreatePasteUseCase struct {
	pasteRepository 	pasteRepositories.PasteRepository
	userRepository 	 	userRepositories.UserRepository
	pasteGateway       	pasteGateways.PasteGateway
}

func NewCreatePasteUseCase(pasteRepository pasteRepositories.PasteRepository, userRepository userRepositories.UserRepository, pasteGateway pasteGateways.PasteGateway) *CreatePasteUseCase {
	return &CreatePasteUseCase{pasteRepository: pasteRepository, userRepository: userRepository, pasteGateway: pasteGateway}
}

func (uc *CreatePasteUseCase) Execute(input CreatePasteInput) (*CreatePasteOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	paste, err := domain.Paste{}.New(
		uc.pasteGateway.GetId(),
		input.UserID,
		input.Title,
		input.Text,
		input.ExpirationType,
		input.Exposure,
		input.Folder,
		input.Password,
		input.Tags,
	)
	if err != nil {
		return nil, err
	}

	if err := uc.pasteRepository.Save(paste); err != nil {
		return nil, err
	}

	return &CreatePasteOutput{Paste: paste}, nil
}
