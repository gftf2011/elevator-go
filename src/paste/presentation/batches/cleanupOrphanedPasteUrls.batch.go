package batches

import (
	"context"
	"time"

	pasteUsecases "paste-bin-go/src/paste/usecases"
)

type CleanupOrphanedPasteUrlsBatch struct {
	maxAge  time.Duration
	useCase *pasteUsecases.CleanupOrphanedPasteUrlsUseCase
}

func NewCleanupOrphanedPasteUrlsBatch(
	maxAge time.Duration,
	useCase *pasteUsecases.CleanupOrphanedPasteUrlsUseCase,
) *CleanupOrphanedPasteUrlsBatch {
	return &CleanupOrphanedPasteUrlsBatch{maxAge: maxAge, useCase: useCase}
}

func (b *CleanupOrphanedPasteUrlsBatch) Run(_ context.Context) error {
	_, err := b.useCase.Execute(pasteUsecases.CleanupOrphanedPasteUrlsInput{
		OlderThan: b.maxAge,
	})
	return err
}
