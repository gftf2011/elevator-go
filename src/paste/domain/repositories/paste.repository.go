package repositories

import (
	"errors"

	"paste-bin-go/src/paste/domain"
)

var ErrDuplicatePasteCode = errors.New("paste code already in use")

type PasteRepository interface {
	Save(paste *domain.Paste) error
	FindByCode(code string) (*domain.Paste, error)
	FindPublic(limit, offset int, titleSearch string) ([]*domain.Paste, error)
	CountPublic(titleSearch string) (int64, error)
	FindByUserID(userID string) ([]*domain.Paste, error)
	DeleteByCode(code string) error
}
