package usecases

import (
	"paste-bin-go/src/paste/domain"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

const defaultPageSize = 20

type GetUserPastesInput struct {
	UserID   string
	Page     int
	PageSize int
}

type GetUserPastesOutput struct {
	Pastes     []*domain.Paste
	Page       int
	PageSize   int
	TotalItems int
	TotalPages int
}

type GetUserPastesUseCase struct {
	uow sharedPorts.UnitOfWork
}

func NewGetUserPastesUseCase(uow sharedPorts.UnitOfWork) *GetUserPastesUseCase {
	return &GetUserPastesUseCase{uow: uow}
}

func (uc *GetUserPastesUseCase) Execute(input GetUserPastesInput) (*GetUserPastesOutput, error) {
	page := max(input.Page, 1)
	pageSize := input.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	}

	pastes, err := uc.uow.PasteRepository().FindByUserID(input.UserID)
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

	return &GetUserPastesOutput{
		Pastes:     active[start:end],
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}
