package usecases

import (
	"errors"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreatePasteInput struct {
	UserID         string
	Title          *string
	Text           string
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
	pasteRepository pasteRepositories.PasteRepository
	userRepository  userRepositories.UserRepository
	pasteGateway    pasteGateways.PasteGateway
	storageGateway  pasteGateways.PasteStorageGateway
	mediator        sharedEvents.EventMediator
}

func NewCreatePasteUseCase(
	pasteRepository pasteRepositories.PasteRepository,
	userRepository userRepositories.UserRepository,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
	mediator sharedEvents.EventMediator,
) *CreatePasteUseCase {
	return &CreatePasteUseCase{
		pasteRepository: pasteRepository,
		userRepository:  userRepository,
		pasteGateway:    pasteGateway,
		storageGateway:  storageGateway,
		mediator:        mediator,
	}
}

func (uc *CreatePasteUseCase) Execute(input CreatePasteInput) (*CreatePasteOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	id := uc.pasteGateway.GetId()

	bucketPath, err := uc.storageGateway.Upload(id, input.Text)
	if err != nil {
		return nil, err
	}

	paste, err := domain.Paste{}.New(
		id,
		input.UserID,
		input.Title,
		bucketPath,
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
