package usecases

import (
	"errors"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	userRepositories "paste-bin-go/src/user/domain/repositories"
	"paste-bin-go/src/paste/usecases/ports"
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
	uow            ports.PasteUnitOfWork
	userRepository userRepositories.UserRepository
	storageGateway pasteGateways.PasteStorageGateway
	mediator       sharedEvents.EventMediator
}

func NewCreatePasteUseCase(
	uow ports.PasteUnitOfWork,
	userRepository userRepositories.UserRepository,
	storageGateway pasteGateways.PasteStorageGateway,
	mediator sharedEvents.EventMediator,
) *CreatePasteUseCase {
	return &CreatePasteUseCase{
		uow:            uow,
		userRepository: userRepository,
		storageGateway: storageGateway,
		mediator:       mediator,
	}
}

func (uc *CreatePasteUseCase) Execute(input CreatePasteInput) (*CreatePasteOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	var paste *domain.Paste
	var bucketPath string

	if err := uc.uow.Do(func(uow ports.PasteUnitOfWork) error {
		pasteUrl, err := uow.PasteUrlRepository().FindByCode(input.Code)
		if err != nil {
			return err
		}
		if pasteUrl == nil {
			return errors.New("paste url not found")
		}
		bucketPath = pasteUrl.BucketPath

		p, err := domain.Paste{}.New(
			input.Code,
			input.UserID,
			input.Title,
			&input.ExpirationType,
			input.Exposure,
			input.Folder,
			input.Password,
			input.Tags,
		)
		if err != nil {
			return err
		}

		if err := uow.PasteRepository().Save(p); err != nil {
			return err
		}

		paste = p
		return nil
	}); err != nil {
		return nil, err
	}

	if err := uc.storageGateway.UpdateObjectTags(bucketPath, input.ExpirationType); err != nil {
		return nil, err
	}

	for _, event := range paste.PullEvents() {
		uc.mediator.Publish(event)
	}

	return &CreatePasteOutput{Paste: paste}, nil
}
