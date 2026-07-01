package usecases

import (
	"time"

	"github.com/google/uuid"

	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

type CreateSignedUploadUrlInput struct {
	UserID     string
	Expiration time.Duration
}

type CreateSignedUploadUrlOutput struct {
	Code         string
	UploadUrl    string
	UploadFields map[string]string
}

type CreateSignedUploadUrlUseCase struct {
	uow            sharedPorts.UnitOfWork
	pasteGateway   pasteGateways.PasteGateway
	storageGateway pasteGateways.PasteStorageGateway
}

func NewCreateSignedUploadUrlUseCase(
	uow sharedPorts.UnitOfWork,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
) *CreateSignedUploadUrlUseCase {
	return &CreateSignedUploadUrlUseCase{
		uow:            uow,
		pasteGateway:   pasteGateway,
		storageGateway: storageGateway,
	}
}

func (uc *CreateSignedUploadUrlUseCase) Execute(input CreateSignedUploadUrlInput) (*CreateSignedUploadUrlOutput, error) {
	code := uc.pasteGateway.GetId()

	uploadUrl, uploadFields, objectUrl, err := uc.storageGateway.GetSignedUploadUrl(code, input.Expiration)
	if err != nil {
		return nil, err
	}

	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
		return uow.PasteUrlRepository().Save(pasteRepositories.PasteUrl{
			ID:         uuid.New(),
			Code:       code,
			BucketPath: objectUrl,
			UserID:     input.UserID,
			CreatedAt:  time.Now(),
		})
	}); err != nil {
		return nil, err
	}

	return &CreateSignedUploadUrlOutput{
		Code:         code,
		UploadUrl:    uploadUrl,
		UploadFields: uploadFields,
	}, nil
}
