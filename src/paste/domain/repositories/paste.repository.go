package repositories

import "paste-bin-go/src/paste/domain"

type PasteRepository interface {
	Save(paste *domain.Paste) error
	FindByCode(code string) (*domain.Paste, error)
	FindByUserID(userID string) ([]*domain.Paste, error)
	DeleteByCode(code string) error
}
