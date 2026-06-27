package batches

import (
	"context"

	pasteUsecases "paste-bin-go/src/paste/usecases"
)

type SeedPasteCodeBatch struct {
	max                int64
	chunkSize          int64
	getCounterUseCase  *pasteUsecases.GetPasteCodeCounterUseCase
	generateUseCase    *pasteUsecases.GeneratePasteCodesUseCase
	saveCodesUseCase   *pasteUsecases.SavePasteCodesUseCase
	saveCounterUseCase *pasteUsecases.SavePasteCodeCounterUseCase
}

func NewSeedPasteCodeBatch(
	max int64,
	chunkSize int64,
	getCounterUseCase *pasteUsecases.GetPasteCodeCounterUseCase,
	generateUseCase *pasteUsecases.GeneratePasteCodesUseCase,
	saveCodesUseCase *pasteUsecases.SavePasteCodesUseCase,
	saveCounterUseCase *pasteUsecases.SavePasteCodeCounterUseCase,
) *SeedPasteCodeBatch {
	return &SeedPasteCodeBatch{
		max:                max,
		chunkSize:          chunkSize,
		getCounterUseCase:  getCounterUseCase,
		generateUseCase:    generateUseCase,
		saveCodesUseCase:   saveCodesUseCase,
		saveCounterUseCase: saveCounterUseCase,
	}
}

func (b *SeedPasteCodeBatch) Run(ctx context.Context) error {
	counterOutput, err := b.getCounterUseCase.Execute()
	if err != nil {
		return err
	}
	counter := counterOutput.Counter
	limit := b.max + counter

	for counter+b.chunkSize <= limit {
		if err := b.batchProcess(ctx, counter, counter+b.chunkSize); err != nil {
			return err
		}
		counter += b.chunkSize
	}

	if counter < limit {
		return b.batchProcess(ctx, counter, limit)
	}
	return nil
}

func (b *SeedPasteCodeBatch) batchProcess(_ context.Context, start, end int64) error {
	generated, err := b.generateUseCase.Execute(pasteUsecases.GeneratePasteCodesInput{
		Start: start,
		End:   end,
	})
	if err != nil {
		return err
	}

	if err := b.saveCodesUseCase.Execute(pasteUsecases.SavePasteCodesInput{Codes: generated.Codes}); err != nil {
		return err
	}

	if generated.LastCode != nil {
		if err := b.saveCounterUseCase.Execute(pasteUsecases.SavePasteCodeCounterInput{Counter: *generated.LastCode}); err != nil {
			return err
		}
	}
	return nil
}
