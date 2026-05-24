package repositories

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

type pasteModel struct {
	ID             string    `gorm:"column:id;primaryKey"`
	UserID         string    `gorm:"column:user_id"`
	Title          *string   `gorm:"column:title"`
	BucketPath     string    `gorm:"column:bucket_path"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime:false"`
	ExpirationType int       `gorm:"column:expiration_type"`
	Exposure       int       `gorm:"column:exposure"`
	Folder         *string   `gorm:"column:folder"`
	Password       *string   `gorm:"column:password"`
	Salt           *string   `gorm:"column:salt"`
	Tags           *string   `gorm:"column:tags"`
}

func (pasteModel) TableName() string { return "pastes" }

const hashPartitions = 62

func MigratePasteTable(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS pastes (
			id              VARCHAR      NOT NULL,
			user_id         VARCHAR      NOT NULL,
			title           VARCHAR,
			bucket_path     VARCHAR      NOT NULL,
			created_at      TIMESTAMPTZ  NOT NULL,
			expiration_type INTEGER      NOT NULL,
			exposure        INTEGER      NOT NULL,
			folder          VARCHAR,
			password        VARCHAR,
			salt            VARCHAR,
			tags            TEXT,
			PRIMARY KEY (id)
		) PARTITION BY HASH (id);
	`).Error; err != nil {
		return err
	}

	for i := range hashPartitions {
		if err := db.Exec(fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS pastes_p%d
				PARTITION OF pastes
				FOR VALUES WITH (modulus %d, remainder %d);
		`, i, hashPartitions, i)).Error; err != nil {
			return err
		}
	}

	return nil
}

func toModel(paste *domain.Paste) (*pasteModel, error) {
	var tagsJSON *string
	if paste.Tags != nil {
		b, err := json.Marshal(*paste.Tags)
		if err != nil {
			return nil, err
		}
		s := string(b)
		tagsJSON = &s
	}

	return &pasteModel{
		ID:             paste.ID,
		UserID:         paste.UserId,
		Title:          paste.Title,
		BucketPath:     paste.BucketPath,
		CreatedAt:      paste.CreatedAt,
		ExpirationType: int(paste.ExpirationType),
		Exposure:       int(paste.Exposure),
		Folder:         paste.Folder,
		Password:       paste.Password,
		Salt:           paste.Salt,
		Tags:           tagsJSON,
	}, nil
}

func toDomain(m *pasteModel) (*domain.Paste, error) {
	var tags *[]string
	if m.Tags != nil {
		var t []string
		if err := json.Unmarshal([]byte(*m.Tags), &t); err != nil {
			return nil, err
		}
		tags = &t
	}

	return domain.Paste{}.Existing(
		m.ID,
		m.UserID,
		m.Title,
		m.BucketPath,
		pasteEnums.EXPIRATION_TYPE(m.ExpirationType),
		domain.EXPOSURE(m.Exposure),
		m.Folder,
		m.Password,
		m.Salt,
		tags,
		m.CreatedAt,
	)
}

type GormPasteRepository struct {
	db *gorm.DB
}

func NewGormPasteRepository(db *gorm.DB) *GormPasteRepository {
	return &GormPasteRepository{db: db}
}

func (r *GormPasteRepository) Save(paste *domain.Paste) error {
	model, err := toModel(paste)
	if err != nil {
		return err
	}
	return r.db.Create(model).Error
}

func (r *GormPasteRepository) FindById(id string) (*domain.Paste, error) {
	var model pasteModel
	err := r.db.Where("id = ?", id).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&model)
}
