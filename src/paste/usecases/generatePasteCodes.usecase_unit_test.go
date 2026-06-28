package usecases

import "testing"

func TestGeneratePasteCodes_WhenStartEqualsEnd_ThenShouldReturnEmptyCodesAndNoLastCode(t *testing.T) {
	uc := NewGeneratePasteCodesUseCase()

	output, err := uc.Execute(GeneratePasteCodesInput{Start: 10, End: 10})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Codes) != 0 {
		t.Errorf("expected 0 codes, got %d", len(output.Codes))
	}
	if output.LastCode != nil {
		t.Errorf("expected LastCode nil, got %q", *output.LastCode)
	}
}

func TestGeneratePasteCodes_WhenStartGreaterThanEnd_ThenShouldReturnEmptyCodesAndNoLastCode(t *testing.T) {
	uc := NewGeneratePasteCodesUseCase()

	output, err := uc.Execute(GeneratePasteCodesInput{Start: 10, End: 5})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Codes) != 0 {
		t.Errorf("expected 0 codes, got %d", len(output.Codes))
	}
	if output.LastCode != nil {
		t.Errorf("expected LastCode nil, got %q", *output.LastCode)
	}
}

func TestGeneratePasteCodes_WhenRangeIsValid_ThenShouldReturnCorrectNumberOfCodes(t *testing.T) {
	uc := NewGeneratePasteCodesUseCase()

	output, err := uc.Execute(GeneratePasteCodesInput{Start: 0, End: 5})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Codes) != 5 {
		t.Errorf("expected 5 codes, got %d", len(output.Codes))
	}
}

func TestGeneratePasteCodes_WhenRangeIsValid_ThenAllCodesShouldBe8Characters(t *testing.T) {
	uc := NewGeneratePasteCodesUseCase()

	output, err := uc.Execute(GeneratePasteCodesInput{Start: 0, End: 10})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, code := range output.Codes {
		if len(code) != codeLength {
			t.Errorf("expected code length %d, got %d for code %q", codeLength, len(code), code)
		}
	}
}

func TestGeneratePasteCodes_WhenRangeIsValid_ThenLastCodeShouldBeSetToEncodedEnd(t *testing.T) {
	uc := NewGeneratePasteCodesUseCase()

	output, err := uc.Execute(GeneratePasteCodesInput{Start: 0, End: 3})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.LastCode == nil {
		t.Fatal("expected LastCode to be set, got nil")
	}
	expected := encodeBase62(2)
	if *output.LastCode != expected {
		t.Errorf("expected LastCode %q, got %q", expected, *output.LastCode)
	}
}

func TestGeneratePasteCodes_WhenRangeIsValid_ThenCodesShouldBeUniqueAndOrdered(t *testing.T) {
	uc := NewGeneratePasteCodesUseCase()

	output, err := uc.Execute(GeneratePasteCodesInput{Start: 100, End: 110})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	seen := make(map[string]struct{}, len(output.Codes))
	for _, code := range output.Codes {
		if _, exists := seen[code]; exists {
			t.Errorf("duplicate code %q in output", code)
		}
		seen[code] = struct{}{}
	}
}
