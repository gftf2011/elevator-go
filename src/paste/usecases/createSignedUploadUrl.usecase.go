package usecases

import (
	"errors"
	"time"

	"github.com/google/uuid"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreateSignedUploadUrlInput struct {
	UserID         string
	Expiration     time.Duration
	ExpirationType pasteEnums.EXPIRATION_TYPE
}

type CreateSignedUploadUrlOutput struct {
	Code      string
	SignedUrl string
}

type CreateSignedUploadUrlUseCase struct {
	userRepository    userRepositories.UserRepository
	pasteUrlRepository pasteRepositories.PasteUrlRepository
	pasteGateway      pasteGateways.PasteGateway
	storageGateway    pasteGateways.PasteStorageGateway
}

func NewCreateSignedUploadUrlUseCase(
	userRepository userRepositories.UserRepository,
	pasteUrlRepository pasteRepositories.PasteUrlRepository,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
) *CreateSignedUploadUrlUseCase {
	return &CreateSignedUploadUrlUseCase{
		userRepository:    userRepository,
		pasteUrlRepository: pasteUrlRepository,
		pasteGateway:      pasteGateway,
		storageGateway:    storageGateway,
	}
}

func (uc *CreateSignedUploadUrlUseCase) Execute(input CreateSignedUploadUrlInput) (*CreateSignedUploadUrlOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	code := uc.pasteGateway.GetId()

	signedUrl, objectUrl, err := uc.storageGateway.GetSignedUploadUrl(code, input.Expiration, input.ExpirationType)
	if err != nil {
		return nil, err
	}

	if err := uc.pasteUrlRepository.Save(pasteRepositories.PasteUrl{
		ID:         uuid.New(),
		Code:       code,
		BucketPath: objectUrl,
	}); err != nil {
		return nil, err
	}

	return &CreateSignedUploadUrlOutput{
		Code:      code,
		SignedUrl: signedUrl,
	}, nil
}
