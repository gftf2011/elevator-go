package usecases

import (
	pasteValidation "paste-bin-go/src/paste/domain/validation"
	"paste-bin-go/src/shared/domain/notification"
)

const (
	base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base62      = 62
	codeLength  = 8
)

type GeneratePasteCodesInput struct {
	Start int64
	End   int64
}

type GeneratePasteCodesOutput struct {
	Codes    []string
	LastCode *string
}

type GeneratePasteCodesUseCase struct{}

func NewGeneratePasteCodesUseCase() *GeneratePasteCodesUseCase {
	return &GeneratePasteCodesUseCase{}
}

func (uc *GeneratePasteCodesUseCase) Execute(input GeneratePasteCodesInput) (*GeneratePasteCodesOutput, error) {
	var codes []string
	var lastCode string
	hasLastCode := false
	n := &notification.Notification{}

	for num := input.Start; num < input.End; num++ {
		code := encodeBase62(num)
		lastCode = code
		hasLastCode = true
		pasteValidation.Code.Validate(code, n)
		if n.HasErrors() {
			n.ClearErrors()
			continue
		}
		codes = append(codes, code)
	}

	output := &GeneratePasteCodesOutput{Codes: codes}
	if hasLastCode {
		output.LastCode = &lastCode
	}
	return output, nil
}

func encodeBase62(num int64) string {
	buf := make([]byte, codeLength)
	for i := codeLength - 1; i >= 0; i-- {
		buf[i] = base62Chars[num%base62]
		num /= base62
	}
	return string(buf)
}
