package usecases

import (
	"paste-bin-go/src/paste/domain"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

const defaultPageSize = 20

type GetPublicPastesInput struct {
	Page     int
	PageSize int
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

	pastes, err := uc.uow.PasteRepository().FindPublic()
	if err != nil {
		return nil, err
	}

	active := make([]*domain.Paste, 0, len(pastes))
	for _, p := range pastes {
		if !p.IsExpired() {
			active = append(active, p)
		}
	}

	totalItems := len(active)
	totalPages := (totalItems + pageSize - 1) / pageSize

	start := min((page-1)*pageSize, totalItems)
	end := min(start+pageSize, totalItems)

	return &GetPublicPastesOutput{
		Pastes:     active[start:end],
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}
