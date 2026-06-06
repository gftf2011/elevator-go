package repositories

import "github.com/google/uuid"

type PasteUrl struct {
	ID         uuid.UUID
	Code       string
	BucketPath string
}

type PasteUrlRepository interface {
	Save(pasteUrl PasteUrl) error
	FindByCode(code string) (*PasteUrl, error)
}
