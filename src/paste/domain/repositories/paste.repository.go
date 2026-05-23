package repositories

import "paste-bin-go/src/paste/domain"

type PasteRepository interface {
	Save(paste *domain.Paste) error
}
