package usecases

import (
	"errors"
	"log"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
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
	pasteUrl, err := uc.uow.PasteUrlRepository().FindByCode(input.Code)
	if err != nil {
		return nil, err
	}
	if pasteUrl == nil {
		return nil, sharedErrors.New(sharedErrors.NotFound, "paste url not found")
	}
	if pasteUrl.UserID != input.UserID {
		return nil, sharedErrors.New(sharedErrors.Unauthorized, "paste code does not belong to this user")
	}

	finalUrl, err := uc.storageGateway.CloneObject(pasteUrl.BucketPath, input.Code)
	if err != nil {
		if errors.Is(err, pasteGateways.ErrSourceObjectNotFound) {
			return nil, sharedErrors.New(sharedErrors.NotFound, "paste content not found")
		}
		return nil, err
	}

	var paste *domain.Paste
	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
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
			if errors.Is(err, pasteRepositories.ErrDuplicatePasteCode) {
				return sharedErrors.New(sharedErrors.Conflict, "paste code already in use")
			}
			return err
		}

		paste = p
		return uow.PasteUrlRepository().UpdateBucketPath(input.Code, finalUrl)
	}); err != nil {
		_ = uc.storageGateway.DeleteObject(finalUrl)
		return nil, err
	}

	go func() {
		if err := uc.storageGateway.UpdateObjectTags(finalUrl, input.ExpirationType); err != nil {
			log.Printf("UpdateObjectTags failed for %s: %v", finalUrl, err)
		}
	}()

	for _, event := range paste.PullEvents() {
		uc.mediator.Publish(event)
	}

	return &CreatePasteOutput{Paste: paste}, nil
}
