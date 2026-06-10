package pasteurl

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
)

type pasteUrlModel struct {
	ID         string `gorm:"column:id;primaryKey"`
	PasteCode  string `gorm:"column:paste_code;uniqueIndex"`
	BucketPath string `gorm:"column:bucket_path"`
}

func (pasteUrlModel) TableName() string { return "paste_urls" }

const hashPartitions = 62

func MigratePasteUrlTable(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS paste_urls (
			id           VARCHAR NOT NULL,
			paste_code   VARCHAR NOT NULL,
			bucket_path  VARCHAR NOT NULL,
			PRIMARY KEY (id, paste_code),
			UNIQUE       (paste_code)
		) PARTITION BY HASH (paste_code);
	`).Error; err != nil {
		return err
	}

	for i := range hashPartitions {
		if err := db.Exec(fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS paste_urls_p%d
				PARTITION OF paste_urls
				FOR VALUES WITH (modulus %d, remainder %d);
		`, i, hashPartitions, i)).Error; err != nil {
			return err
		}
	}

	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS paste_urls_paste_code_idx ON paste_urls (paste_code);
	`).Error; err != nil {
		return err
	}

	return nil
}

type GormPasteUrlRepository struct {
	db *gorm.DB
}

func NewGormPasteUrlRepository(db *gorm.DB) *GormPasteUrlRepository {
	return &GormPasteUrlRepository{db: db}
}

func (r *GormPasteUrlRepository) Save(pasteUrl pasteRepositories.PasteUrl) error {
	return r.db.Create(&pasteUrlModel{
		ID:         pasteUrl.ID.String(),
		PasteCode:  pasteUrl.Code,
		BucketPath: pasteUrl.BucketPath,
	}).Error
}

func (r *GormPasteUrlRepository) FindByCode(pasteCode string) (*pasteRepositories.PasteUrl, error) {
	var model pasteUrlModel
	err := r.db.Where("paste_code = ?", pasteCode).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(model.ID)
	if err != nil {
		return nil, err
	}
	return &pasteRepositories.PasteUrl{
		ID:         id,
		Code:       model.PasteCode,
		BucketPath: model.BucketPath,
	}, nil
}
