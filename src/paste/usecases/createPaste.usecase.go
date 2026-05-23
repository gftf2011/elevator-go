package usecases

import (
	"errors"

	"paste-bin-go/src/paste/domain"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreatePasteInput struct {
	ID             string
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
	pasteRepository pasteRepositories.PasteRepository
	userRepository  userRepositories.UserRepository
}

func NewCreatePasteUseCase(pasteRepository pasteRepositories.PasteRepository, userRepository userRepositories.UserRepository) *CreatePasteUseCase {
	return &CreatePasteUseCase{pasteRepository: pasteRepository, userRepository: userRepository}
}

func (uc *CreatePasteUseCase) Execute(input CreatePasteInput) (*CreatePasteOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	paste, err := domain.Paste{}.New(
		input.ID,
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
