package usecases

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

const testUserID = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"

func activePaste(code string) *pasteDomain.Paste {
	title := "Title"
	p, _ := pasteDomain.Paste{}.Existing(
		uuid.New(), code, testUserID, &title,
		pasteEnums.NEVER, pasteDomain.PUBLIC,
		nil, nil, nil, nil,
		time.Now(),
	)
	return p
}

func expiredPaste(code string) *pasteDomain.Paste {
	title := "Title"
	p, _ := pasteDomain.Paste{}.Existing(
		uuid.New(), code, testUserID, &title,
		pasteEnums.TEN_MINUTES, pasteDomain.PUBLIC,
		nil, nil, nil, nil,
		time.Now().Add(-20*time.Minute),
	)
	return p
}

func TestGetUserPastes_WhenRepositoryFails_ThenShouldReturnError(t *testing.T) {
	uc := NewGetUserPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{findByUserIDErr: errors.New("db error")}},
	)

	_, err := uc.Execute(GetUserPastesInput{UserID: testUserID})

	if err == nil {
		t.Fatal("expected error when repository fails, got nil")
	}
	if err.Error() != "db error" {
		t.Errorf("expected error %q, got %q", "db error", err.Error())
	}
}

func TestGetUserPastes_WhenNoPastesExist_ThenShouldReturnEmptySlice(t *testing.T) {
	uc := NewGetUserPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{pastes: []*pasteDomain.Paste{}}},
	)

	output, err := uc.Execute(GetUserPastesInput{UserID: testUserID})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Pastes) != 0 {
		t.Errorf("expected 0 pastes, got %d", len(output.Pastes))
	}
}

func TestGetUserPastes_WhenAllPastesAreActive_ThenShouldReturnAllPastes(t *testing.T) {
	p1 := activePaste("aB3x9Z1q")
	p2 := activePaste("cD4y8W2r")
	uc := NewGetUserPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{pastes: []*pasteDomain.Paste{p1, p2}}},
	)

	output, err := uc.Execute(GetUserPastesInput{UserID: testUserID})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Pastes) != 2 {
		t.Errorf("expected 2 pastes, got %d", len(output.Pastes))
	}
}

func TestGetUserPastes_WhenSomePastesAreExpired_ThenShouldReturnOnlyActivePastes(t *testing.T) {
	active := activePaste("aB3x9Z1q")
	expired := expiredPaste("eF5z7V3s")
	uc := NewGetUserPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{pastes: []*pasteDomain.Paste{active, expired}}},
	)

	output, err := uc.Execute(GetUserPastesInput{UserID: testUserID})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Pastes) != 1 {
		t.Errorf("expected 1 active paste, got %d", len(output.Pastes))
	}
	if output.Pastes[0].Code != active.Code {
		t.Errorf("expected active paste code %q, got %q", active.Code, output.Pastes[0].Code)
	}
}

func TestGetUserPastes_WhenAllPastesAreExpired_ThenShouldReturnEmptySlice(t *testing.T) {
	uc := NewGetUserPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{pastes: []*pasteDomain.Paste{
			expiredPaste("eF5z7V3s"),
			expiredPaste("gH6a6U4t"),
		}}},
	)

	output, err := uc.Execute(GetUserPastesInput{UserID: testUserID})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Pastes) != 0 {
		t.Errorf("expected 0 pastes after filtering, got %d", len(output.Pastes))
	}
}
