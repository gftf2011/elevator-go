package pasteurl

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
)

type pasteUrlModel struct {
	ID         string    `gorm:"column:id;primaryKey"`
	PasteCode  string    `gorm:"column:paste_code;uniqueIndex"`
	BucketPath string    `gorm:"column:bucket_path"`
	UserID     string    `gorm:"column:user_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (pasteUrlModel) TableName() string { return "paste_urls" }

const hashPartitions = 62

func MigratePasteUrlTable(db *gorm.DB) error {
	silentDB := db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})

	if err := silentDB.Exec(`
		CREATE TABLE IF NOT EXISTS paste_urls (
			id           VARCHAR     NOT NULL,
			paste_code   VARCHAR     NOT NULL,
			bucket_path  VARCHAR     NOT NULL,
			user_id      VARCHAR     NOT NULL,
			created_at   TIMESTAMPTZ NOT NULL,
			PRIMARY KEY (id, paste_code),
			UNIQUE       (paste_code)
		) PARTITION BY HASH (paste_code);
	`).Error; err != nil {
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			return err
		}
	}

	for i := range hashPartitions {
		if err := silentDB.Exec(fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS paste_urls_p%d
				PARTITION OF paste_urls
				FOR VALUES WITH (modulus %d, remainder %d);
		`, i, hashPartitions, i)).Error; err != nil {
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || (pgErr.Code != "42P07" && pgErr.Code != "23505") {
				return err
			}
		}
	}

	if err := silentDB.Exec(`
		CREATE INDEX IF NOT EXISTS paste_urls_paste_code_idx ON paste_urls (paste_code);
	`).Error; err != nil {
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || (pgErr.Code != "42P07" && pgErr.Code != "23505") {
			return err
		}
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
		UserID:     pasteUrl.UserID,
		CreatedAt:  pasteUrl.CreatedAt,
	}).Error
}

func (r *GormPasteUrlRepository) UpdateBucketPath(code string, bucketPath string) error {
	return r.db.Model(&pasteUrlModel{}).
		Where("paste_code = ?", code).
		Update("bucket_path", bucketPath).Error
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
		UserID:     model.UserID,
		CreatedAt:  model.CreatedAt,
	}, nil
}

