package usecases

import (
	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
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
	uow            sharedPorts.UnitOfWork
	storageGateway pasteGateways.PasteStorageGateway
	mediator       sharedEvents.EventMediator
}

func NewCreatePasteUseCase(
	uow sharedPorts.UnitOfWork,
	storageGateway pasteGateways.PasteStorageGateway,
	mediator sharedEvents.EventMediator,
) *CreatePasteUseCase {
	return &CreatePasteUseCase{
		uow:            uow,
		storageGateway: storageGateway,
		mediator:       mediator,
	}
}

func (uc *CreatePasteUseCase) Execute(input CreatePasteInput) (*CreatePasteOutput, error) {
	var paste *domain.Paste
	var bucketPath string

	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
		user, err := uow.UserRepository().FindById(input.UserID)
		if err != nil {
			return err
		}
		if user == nil {
			return sharedErrors.New(sharedErrors.NotFound, "user not found")
		}

		pasteUrl, err := uow.PasteUrlRepository().FindByCode(input.Code)
		if err != nil {
			return err
		}
		if pasteUrl == nil {
			return sharedErrors.New(sharedErrors.NotFound, "paste url not found")
		}
		bucketPath = pasteUrl.BucketPath

		existing, err := uow.PasteRepository().FindByCode(input.Code)
		if err != nil {
			return err
		}
		if existing != nil {
			return sharedErrors.New(sharedErrors.Conflict, "paste code already in use")
		}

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
