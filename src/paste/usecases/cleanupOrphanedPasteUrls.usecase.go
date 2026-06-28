package usecases

import (
	"time"

	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

type CleanupOrphanedPasteUrlsInput struct {
	OlderThan time.Duration
}

type CleanupOrphanedPasteUrlsOutput struct {
	Deleted int64
}

type CleanupOrphanedPasteUrlsUseCase struct {
	uow sharedPorts.UnitOfWork
}

func NewCleanupOrphanedPasteUrlsUseCase(uow sharedPorts.UnitOfWork) *CleanupOrphanedPasteUrlsUseCase {
	return &CleanupOrphanedPasteUrlsUseCase{uow: uow}
}

func (uc *CleanupOrphanedPasteUrlsUseCase) Execute(input CleanupOrphanedPasteUrlsInput) (*CleanupOrphanedPasteUrlsOutput, error) {
	before := time.Now().Add(-input.OlderThan)
	var deleted int64

	if err := uc.uow.Do(func(uow sharedPorts.UnitOfWork) error {
		n, err := uow.PasteUrlRepository().DeleteOrphanedBefore(before)
		deleted = n
		return err
	}); err != nil {
		return nil, err
	}

	return &CleanupOrphanedPasteUrlsOutput{Deleted: deleted}, nil
}
