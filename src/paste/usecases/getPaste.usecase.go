package usecases

import (
	"time"

	"paste-bin-go/src/paste/domain"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

const downloadUrlExpiration = 15 * time.Minute

type GetPasteInput struct {
	Code     string
	UserID   string
	Password *string
}

type GetPasteOutput struct {
	Paste       *domain.Paste
	DownloadUrl string
}

type GetPasteUseCase struct {
	uow            sharedPorts.UnitOfWork
	storageGateway pasteGateways.PasteStorageGateway
}

func NewGetPasteUseCase(uow sharedPorts.UnitOfWork, storageGateway pasteGateways.PasteStorageGateway) *GetPasteUseCase {
	return &GetPasteUseCase{uow: uow, storageGateway: storageGateway}
}

func (uc *GetPasteUseCase) Execute(input GetPasteInput) (*GetPasteOutput, error) {
	var paste *domain.Paste
	var bucketPath string

	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
		p, err := uow.PasteRepository().FindByCode(input.Code)
		if err != nil {
			return err
		}
		if p == nil {
			return sharedErrors.New(sharedErrors.NotFound, "paste not found")
		}
		if p.IsExpired() {
			return sharedErrors.New(sharedErrors.NotFound, "paste not found")
		}
		if p.Exposure == domain.PRIVATE && p.UserId != input.UserID {
			return sharedErrors.New(sharedErrors.Unauthorized, "access denied")
		}
		if p.Password != nil {
			if input.Password == nil {
				return sharedErrors.New(sharedErrors.Unauthorized, "password required")
			}
			if !p.VerifyPassword(*input.Password) {
				return sharedErrors.New(sharedErrors.Unauthorized, "invalid password")
			}
		}

		pasteUrl, err := uow.PasteUrlRepository().FindByCode(input.Code)
		if err != nil {
			return err
		}
		if pasteUrl == nil {
			return sharedErrors.New(sharedErrors.NotFound, "paste not found")
		}

		paste = p
		bucketPath = pasteUrl.BucketPath
		return nil
	}); err != nil {
		return nil, err
	}

	downloadUrl, err := uc.storageGateway.GetSignedDownloadUrl(bucketPath, downloadUrlExpiration)
	if err != nil {
		return nil, err
	}

	if paste.IsBurnAfterRead() {
		if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
			return uow.PasteRepository().DeleteByCode(input.Code)
		}); err != nil {
			return nil, err
		}
	}

	return &GetPasteOutput{Paste: paste, DownloadUrl: downloadUrl}, nil
}
