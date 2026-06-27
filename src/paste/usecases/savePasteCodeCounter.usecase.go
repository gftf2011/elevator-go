package usecases

import (
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
)

type SavePasteCodeCounterInput struct {
	Counter string
}

type SavePasteCodeCounterUseCase struct {
	pasteGateway pasteGateways.PasteGateway
}

func NewSavePasteCodeCounterUseCase(pasteGateway pasteGateways.PasteGateway) *SavePasteCodeCounterUseCase {
	return &SavePasteCodeCounterUseCase{pasteGateway: pasteGateway}
}

func (uc *SavePasteCodeCounterUseCase) Execute(input SavePasteCodeCounterInput) error {
	return uc.pasteGateway.SaveCounter(input.Counter)
}
