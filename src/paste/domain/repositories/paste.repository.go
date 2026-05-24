package repositories

import (
	"time"

	"paste-bin-go/src/paste/domain"
)

type PasteRepository interface {
	Save(paste *domain.Paste) error
	FindById(id string, exposure *domain.EXPOSURE, from *time.Time) (*domain.Paste, error)
}
