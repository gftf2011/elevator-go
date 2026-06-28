package usecases

import (
	"errors"
	"testing"
)

func TestSavePasteCodeCounter_WhenCounterIsProvided_ThenShouldSaveWithoutError(t *testing.T) {
	uc := NewSavePasteCodeCounterUseCase(&mockPasteGateway{})

	err := uc.Execute(SavePasteCodeCounterInput{Counter: encodeBase62(100)})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSavePasteCodeCounter_WhenGatewayFails_ThenShouldReturnError(t *testing.T) {
	uc := NewSavePasteCodeCounterUseCase(&mockPasteGateway{saveCounterErr: errors.New("redis error")})

	err := uc.Execute(SavePasteCodeCounterInput{Counter: encodeBase62(100)})

	if err == nil {
		t.Fatal("expected error when gateway fails, got nil")
	}
	if err.Error() != "redis error" {
		t.Errorf("expected error %q, got %q", "redis error", err.Error())
	}
}
