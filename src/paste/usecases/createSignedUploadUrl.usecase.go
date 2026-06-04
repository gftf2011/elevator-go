package usecases

import (
	"errors"
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type CreateSignedUploadUrlInput struct {
	UserID         string
	Expiration     time.Duration
	ExpirationType pasteEnums.EXPIRATION_TYPE
}

type CreateSignedUploadUrlOutput struct {
	ID        string
	SignedUrl string
	ObjectUrl string
}

type CreateSignedUploadUrlUseCase struct {
	userRepository userRepositories.UserRepository
	pasteGateway   pasteGateways.PasteGateway
	storageGateway pasteGateways.PasteStorageGateway
}

func NewCreateSignedUploadUrlUseCase(
	userRepository userRepositories.UserRepository,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
) *CreateSignedUploadUrlUseCase {
	return &CreateSignedUploadUrlUseCase{
		userRepository: userRepository,
		pasteGateway:   pasteGateway,
		storageGateway: storageGateway,
	}
}

func (uc *CreateSignedUploadUrlUseCase) Execute(input CreateSignedUploadUrlInput) (*CreateSignedUploadUrlOutput, error) {
	if _, err := uc.userRepository.FindById(input.UserID); err != nil {
		return nil, errors.New("user not found")
	}

	id := uc.pasteGateway.GetId()

	signedUrl, objectUrl, err := uc.storageGateway.GetSignedUploadUrl(id, input.Expiration, input.ExpirationType)
	if err != nil {
		return nil, err
	}

	return &CreateSignedUploadUrlOutput{
		ID:        id,
		SignedUrl: signedUrl,
		ObjectUrl: objectUrl,
	}, nil
}
