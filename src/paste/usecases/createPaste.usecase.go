package usecases

import (
	"errors"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreatePasteInput struct {
	Code           string
	UserID         string
	Title          *string
	ExpirationType pasteEnums.EXPIRATION_TYPE
	Exposure       domain.EXPOSURE
	Folder         *string
	Password       *string
	Tags           *[]string
}

type CreatePasteOutput struct {
	Paste *domain.Paste
}

type CreatePasteUseCase struct {
	pasteRepository    pasteRepositories.PasteRepository
	pasteUrlRepository pasteRepositories.PasteUrlRepository
	userRepository     userRepositories.UserRepository
	mediator           sharedEvents.EventMediator
}

func NewCreatePasteUseCase(
	pasteRepository pasteRepositories.PasteRepository,
	pasteUrlRepository pasteRepositories.PasteUrlRepository,
	userRepository userRepositories.UserRepository,
	mediator sharedEvents.EventMediator,
) *CreatePasteUseCase {
	return &CreatePasteUseCase{
		pasteRepository:    pasteRepository,
		pasteUrlRepository: pasteUrlRepository,
		userRepository:     userRepository,
		mediator:           mediator,
	}
}

func (uc *CreatePasteUseCase) Execute(input CreatePasteInput) (*CreatePasteOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	pasteUrl, err := uc.pasteUrlRepository.FindByCode(input.Code)
	if err != nil {
		return nil, err
	}
	if pasteUrl == nil {
		return nil, errors.New("paste url not found")
	}

	paste, err := domain.Paste{}.New(
		input.Code,
		input.UserID,
		input.Title,
		pasteUrl.BucketPath,
		&input.ExpirationType,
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

	for _, event := range paste.PullEvents() {
		uc.mediator.Publish(event)
	}

	return &CreatePasteOutput{Paste: paste}, nil
}
