package repositories

import (
	"time"

	"github.com/google/uuid"
)

type PasteUrl struct {
	ID         uuid.UUID
	Code       string
	BucketPath string
	UserID     string
	CreatedAt  time.Time
}

type PasteUrlRepository interface {
	Save(pasteUrl PasteUrl) error
	FindByCode(code string) (*PasteUrl, error)
	UpdateBucketPath(code string, bucketPath string) error
	DeleteOrphanedBefore(before time.Time) (int64, error)
}
