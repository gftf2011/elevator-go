package usecases

import (
	"errors"
	"time"

	"github.com/google/uuid"

	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	"paste-bin-go/src/paste/usecases/ports"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreateSignedUploadUrlInput struct {
	UserID     string
	Expiration time.Duration
}

type CreateSignedUploadUrlOutput struct {
	Code      string
	SignedUrl string
}

type CreateSignedUploadUrlUseCase struct {
	uow            ports.PasteUnitOfWork
	userRepository userRepositories.UserRepository
	pasteGateway   pasteGateways.PasteGateway
	storageGateway pasteGateways.PasteStorageGateway
}

func NewCreateSignedUploadUrlUseCase(
	uow ports.PasteUnitOfWork,
	userRepository userRepositories.UserRepository,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
) *CreateSignedUploadUrlUseCase {
	return &CreateSignedUploadUrlUseCase{
		uow:            uow,
		userRepository: userRepository,
		pasteGateway:   pasteGateway,
		storageGateway: storageGateway,
	}
}

func (uc *CreateSignedUploadUrlUseCase) Execute(input CreateSignedUploadUrlInput) (*CreateSignedUploadUrlOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	code := uc.pasteGateway.GetId()

	signedUrl, objectUrl, err := uc.storageGateway.GetSignedUploadUrl(code, input.Expiration)
	if err != nil {
		return nil, err
	}

	if err := uc.uow.Do(func(uow ports.PasteUnitOfWork) error {
		return uow.PasteUrlRepository().Save(pasteRepositories.PasteUrl{
			ID:         uuid.New(),
			Code:       code,
			BucketPath: objectUrl,
		})
	}); err != nil {
		return nil, err
	}

	return &CreateSignedUploadUrlOutput{
		Code:      code,
		SignedUrl: signedUrl,
	}, nil
}
