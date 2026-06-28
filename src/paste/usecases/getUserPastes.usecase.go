package usecases

import (
	"paste-bin-go/src/paste/domain"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

type GetUserPastesInput struct {
	UserID string
}

type GetUserPastesOutput struct {
	Pastes []*domain.Paste
}

type GetUserPastesUseCase struct {
	uow sharedPorts.UnitOfWork
}

func NewGetUserPastesUseCase(uow sharedPorts.UnitOfWork) *GetUserPastesUseCase {
	return &GetUserPastesUseCase{uow: uow}
}

func (uc *GetUserPastesUseCase) Execute(input GetUserPastesInput) (*GetUserPastesOutput, error) {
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

	return &GetUserPastesOutput{Pastes: active}, nil
}
