package usecases

import (
	"strings"

	pasteGateways "paste-bin-go/src/paste/domain/gateways"
)

type GetPasteCodeCounterOutput struct {
	Counter int64
}

type GetPasteCodeCounterUseCase struct {
	pasteGateway pasteGateways.PasteGateway
}

func NewGetPasteCodeCounterUseCase(pasteGateway pasteGateways.PasteGateway) *GetPasteCodeCounterUseCase {
	return &GetPasteCodeCounterUseCase{pasteGateway: pasteGateway}
}

func (uc *GetPasteCodeCounterUseCase) Execute() (*GetPasteCodeCounterOutput, error) {
	value, err := uc.pasteGateway.GetCounter()
	if err != nil {
		return nil, err
	}
	if value == nil {
		return &GetPasteCodeCounterOutput{Counter: 0}, nil
	}
	var counter int64
	for _, ch := range *value {
		counter = counter*base62 + int64(strings.IndexRune(base62Chars, ch))
	}
	return &GetPasteCodeCounterOutput{Counter: counter}, nil
}
