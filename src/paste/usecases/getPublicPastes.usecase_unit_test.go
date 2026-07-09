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

func TestGetPublicPastes_WhenFindPublicFails_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPublicPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{findPublicErr: errors.New("db error")}},
	)

	_, err := uc.Execute(GetPublicPastesInput{})

	if err == nil {
		t.Fatal("expected error when repository fails, got nil")
	}
	if err.Error() != "db error" {
		t.Errorf("expected error %q, got %q", "db error", err.Error())
	}
}

func TestGetPublicPastes_WhenCountPublicFails_ThenShouldReturnError(t *testing.T) {
	uc := NewGetPublicPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{countPublicErr: errors.New("count error")}},
	)

	_, err := uc.Execute(GetPublicPastesInput{})

	if err == nil {
		t.Fatal("expected error when count fails, got nil")
	}
	if err.Error() != "count error" {
		t.Errorf("expected error %q, got %q", "count error", err.Error())
	}
}

func TestGetPublicPastes_WhenRepositoryReturnsPastes_ThenShouldReturnThemAsIs(t *testing.T) {
	p1 := activePaste("aB3x9Z1q")
	p2 := activePaste("cD4y8W2r")
	uc := NewGetPublicPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{pastes: []*pasteDomain.Paste{p1, p2}}},
	)

	output, err := uc.Execute(GetPublicPastesInput{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(output.Pastes) != 2 {
		t.Errorf("expected 2 pastes, got %d", len(output.Pastes))
	}
}

func TestGetPublicPastes_WhenPageAndPageSizeOmitted_ThenShouldDefaultAndRequestFirstOffset(t *testing.T) {
	repo := &mockPasteRepository{}
	uc := NewGetPublicPastesUseCase(&mockUnitOfWork{pasteRepo: repo})

	output, err := uc.Execute(GetPublicPastesInput{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Page != 1 {
		t.Errorf("expected default page 1, got %d", output.Page)
	}
	if output.PageSize != defaultPageSize {
		t.Errorf("expected default page size %d, got %d", defaultPageSize, output.PageSize)
	}
	if repo.gotPublicLimit != defaultPageSize {
		t.Errorf("expected repository to be called with limit %d, got %d", defaultPageSize, repo.gotPublicLimit)
	}
	if repo.gotPublicOffset != 0 {
		t.Errorf("expected repository to be called with offset 0, got %d", repo.gotPublicOffset)
	}
}

func TestGetPublicPastes_WhenPageAndPageSizeGiven_ThenShouldTranslateToLimitAndOffset(t *testing.T) {
	repo := &mockPasteRepository{}
	uc := NewGetPublicPastesUseCase(&mockUnitOfWork{pasteRepo: repo})

	output, err := uc.Execute(GetPublicPastesInput{Page: 3, PageSize: 10})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.Page != 3 {
		t.Errorf("expected page 3, got %d", output.Page)
	}
	if output.PageSize != 10 {
		t.Errorf("expected pageSize 10, got %d", output.PageSize)
	}
	if repo.gotPublicLimit != 10 {
		t.Errorf("expected repository to be called with limit 10, got %d", repo.gotPublicLimit)
	}
	if repo.gotPublicOffset != 20 {
		t.Errorf("expected repository to be called with offset 20, got %d", repo.gotPublicOffset)
	}
}

func TestGetPublicPastes_WhenSearchGiven_ThenShouldPassItToRepository(t *testing.T) {
	repo := &mockPasteRepository{}
	uc := NewGetPublicPastesUseCase(&mockUnitOfWork{pasteRepo: repo})

	_, err := uc.Execute(GetPublicPastesInput{Search: "my title"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.gotPublicSearch != "my title" {
		t.Errorf("expected FindPublic to be called with search %q, got %q", "my title", repo.gotPublicSearch)
	}
	if repo.gotCountSearch != "my title" {
		t.Errorf("expected CountPublic to be called with search %q, got %q", "my title", repo.gotCountSearch)
	}
}

func TestGetPublicPastes_WhenSearchOmitted_ThenShouldPassEmptyStringToRepository(t *testing.T) {
	repo := &mockPasteRepository{}
	uc := NewGetPublicPastesUseCase(&mockUnitOfWork{pasteRepo: repo})

	_, err := uc.Execute(GetPublicPastesInput{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.gotPublicSearch != "" {
		t.Errorf("expected FindPublic to be called with empty search, got %q", repo.gotPublicSearch)
	}
}

func TestGetPublicPastes_WhenTotalDividesEvenlyByPageSize_ThenShouldComputeTotalPages(t *testing.T) {
	uc := NewGetPublicPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{countPublic: 40}},
	)

	output, err := uc.Execute(GetPublicPastesInput{PageSize: 20})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.TotalItems != 40 {
		t.Errorf("expected totalItems 40, got %d", output.TotalItems)
	}
	if output.TotalPages != 2 {
		t.Errorf("expected totalPages 2, got %d", output.TotalPages)
	}
}

func TestGetPublicPastes_WhenTotalDoesNotDivideEvenlyByPageSize_ThenShouldRoundTotalPagesUp(t *testing.T) {
	uc := NewGetPublicPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{countPublic: 41}},
	)

	output, err := uc.Execute(GetPublicPastesInput{PageSize: 20})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.TotalItems != 41 {
		t.Errorf("expected totalItems 41, got %d", output.TotalItems)
	}
	if output.TotalPages != 3 {
		t.Errorf("expected totalPages 3, got %d", output.TotalPages)
	}
}

func TestGetPublicPastes_WhenNoPublicPastesExist_ThenShouldReturnZeroTotals(t *testing.T) {
	uc := NewGetPublicPastesUseCase(
		&mockUnitOfWork{pasteRepo: &mockPasteRepository{}},
	)

	output, err := uc.Execute(GetPublicPastesInput{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output.TotalItems != 0 {
		t.Errorf("expected totalItems 0, got %d", output.TotalItems)
	}
	if output.TotalPages != 0 {
		t.Errorf("expected totalPages 0, got %d", output.TotalPages)
	}
}
