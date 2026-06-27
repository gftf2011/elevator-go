package usecases

import (
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
)

type SavePasteCodesInput struct {
	Codes []string
}

type SavePasteCodesUseCase struct {
	pasteGateway pasteGateways.PasteGateway
}

func NewSavePasteCodesUseCase(pasteGateway pasteGateways.PasteGateway) *SavePasteCodesUseCase {
	return &SavePasteCodesUseCase{pasteGateway: pasteGateway}
}

func (uc *SavePasteCodesUseCase) Execute(input SavePasteCodesInput) error {
	if len(input.Codes) == 0 {
		return nil
	}
	return uc.pasteGateway.SaveIds(input.Codes)
}
