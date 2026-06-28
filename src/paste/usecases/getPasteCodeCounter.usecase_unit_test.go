package usecases

import (
	"errors"
	"testing"
)

func TestGetPasteCodeCounter_WhenCounterIsNil_ThenShouldReturnZero(t *testing.T) {
	uc := NewGetPasteCodeCounterUseCase(&mockPasteGateway{counter: nil})

	output, err := uc.Execute()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Counter != 0 {
		t.Errorf("expected counter 0, got %d", output.Counter)
	}
}

func TestGetPasteCodeCounter_WhenCounterIsSet_ThenShouldReturnDecodedValue(t *testing.T) {
	encoded := encodeBase62(42)
	uc := NewGetPasteCodeCounterUseCase(&mockPasteGateway{counter: &encoded})

	output, err := uc.Execute()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Counter != 42 {
		t.Errorf("expected counter 42, got %d", output.Counter)
	}
}

func TestGetPasteCodeCounter_WhenCounterIsZeroEncoded_ThenShouldReturnZero(t *testing.T) {
	encoded := encodeBase62(0)
	uc := NewGetPasteCodeCounterUseCase(&mockPasteGateway{counter: &encoded})

	output, err := uc.Execute()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Counter != 0 {
		t.Errorf("expected counter 0, got %d", output.Counter)
	}
}

func TestGetPasteCodeCounter_WhenGatewayFails_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPasteCodeCounterUseCase(&mockPasteGateway{getCounterErr: errors.New("redis error")})

	_, err := uc.Execute()

	if err == nil {
		t.Fatal("expected error when gateway fails, got nil")
	}
	if err.Error() != "redis error" {
		t.Errorf("expected error %q, got %q", "redis error", err.Error())
	}
}
