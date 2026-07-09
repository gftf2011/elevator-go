package usecases

import (
	"paste-bin-go/src/paste/domain"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

const defaultPageSize = 20

type GetPublicPastesInput struct {
	Page     int
	PageSize int
	Search   string
}

type GetPublicPastesOutput struct {
	Pastes     []*domain.Paste
	Page       int
	PageSize   int
	TotalItems int
	TotalPages int
}

type GetPublicPastesUseCase struct {
	uow sharedPorts.UnitOfWork
}

func NewGetPublicPastesUseCase(uow sharedPorts.UnitOfWork) *GetPublicPastesUseCase {
	return &GetPublicPastesUseCase{uow: uow}
}

func (uc *GetPublicPastesUseCase) Execute(input GetPublicPastesInput) (*GetPublicPastesOutput, error) {
	page := max(input.Page, 1)
	pageSize := input.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	}

	pastes, err := uc.uow.PasteRepository().FindPublic(pageSize, (page-1)*pageSize, input.Search)
	if err != nil {
		return nil, err
	}

	totalItems, err := uc.uow.PasteRepository().CountPublic(input.Search)
	if err != nil {
		return nil, err
	}

	totalPages := (int(totalItems) + pageSize - 1) / pageSize

	return &GetPublicPastesOutput{
		Pastes:     pastes,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: int(totalItems),
		TotalPages: totalPages,
	}, nil
}
