package usecases

import (
	"errors"
	"testing"
)

func TestSavePasteCodes_WhenCodesIsEmpty_ThenShouldReturnNilWithoutCallingGateway(t *testing.T) {
	gw := &mockPasteGateway{saveIdsErr: errors.New("should not be called")}
	uc := NewSavePasteCodesUseCase(gw)

	err := uc.Execute(SavePasteCodesInput{Codes: []string{}})

	if err != nil {
		t.Fatalf("expected nil when codes is empty, got: %v", err)
	}
}

func TestSavePasteCodes_WhenCodesAreProvided_ThenShouldSaveWithoutError(t *testing.T) {
	uc := NewSavePasteCodesUseCase(&mockPasteGateway{})

	err := uc.Execute(SavePasteCodesInput{Codes: []string{"aB3x9Z1q", "bC4y0A2r"}})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSavePasteCodes_WhenGatewayFails_ThenShouldReturnError(t *testing.T) {
	uc := NewSavePasteCodesUseCase(&mockPasteGateway{saveIdsErr: errors.New("redis error")})

	err := uc.Execute(SavePasteCodesInput{Codes: []string{"aB3x9Z1q"}})

	if err == nil {
		t.Fatal("expected error when gateway fails, got nil")
	}
	if err.Error() != "redis error" {
		t.Errorf("expected error %q, got %q", "redis error", err.Error())
	}
}
