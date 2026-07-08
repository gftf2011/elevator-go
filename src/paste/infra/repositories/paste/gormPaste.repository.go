package paste

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
)

type pasteModel struct {
	ID             uuid.UUID `gorm:"column:id;type:uuid;primaryKey"`
	UserID         string    `gorm:"column:user_id"`
	Code           string    `gorm:"column:code;primaryKey"`
	Title          *string   `gorm:"column:title"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime:false"`
	ExpirationType int       `gorm:"column:expiration_type"`
	Exposure       int       `gorm:"column:exposure"`
	Folder         *string   `gorm:"column:folder"`
	Password       *string   `gorm:"column:password"`
	Salt           *string   `gorm:"column:salt"`
	Tags           *string   `gorm:"column:tags"`
}

func (pasteModel) TableName() string { return "pastes" }

func MigratePasteTable(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS pastes (
			id              UUID        NOT NULL,
			user_id         VARCHAR     NOT NULL,
			code            VARCHAR     NOT NULL,
			title           VARCHAR,
			created_at      TIMESTAMPTZ NOT NULL,
			expiration_type INTEGER     NOT NULL,
			exposure        INTEGER     NOT NULL,
			folder          VARCHAR,
			password        VARCHAR,
			salt            VARCHAR,
			tags            TEXT,
			PRIMARY KEY (id, code)
		);
	`).Error; err != nil {
		return err
	}

	silentDB := db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	for _, ddl := range []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS pastes_code_idx ON pastes (code)`,
		`CREATE INDEX IF NOT EXISTS pastes_user_id_idx ON pastes (user_id)`,
	} {
		if err := silentDB.Exec(ddl).Error; err != nil {
			var pgErr *pgconn.PgError
			// 42P07: duplicate object, 23505: unique violation on pg_class (concurrent IF NOT EXISTS race)
			if errors.As(err, &pgErr) && (pgErr.Code == "42P07" || pgErr.Code == "23505") {
				continue
			}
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
		Code:           paste.Code,
		Title:          paste.Title,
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
		m.Code,
		m.UserID,
		m.Title,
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
	if err := r.db.Create(model).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return pasteRepositories.ErrDuplicatePasteCode
		}
		return err
	}
	return nil
}

func (r *GormPasteRepository) DeleteByCode(code string) error {
	return r.db.Where("code = ?", code).Delete(&pasteModel{}).Error
}

func (r *GormPasteRepository) FindPublic() ([]*domain.Paste, error) {
	var models []pasteModel
	if err := r.db.Where("exposure = ?", int(domain.PUBLIC)).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	pastes := make([]*domain.Paste, 0, len(models))
	for i := range models {
		p, err := toDomain(&models[i])
		if err != nil {
			return nil, err
		}
		pastes = append(pastes, p)
	}
	return pastes, nil
}

func (r *GormPasteRepository) FindByUserID(userID string) ([]*domain.Paste, error) {
	var models []pasteModel
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	pastes := make([]*domain.Paste, 0, len(models))
	for i := range models {
		p, err := toDomain(&models[i])
		if err != nil {
			return nil, err
		}
		pastes = append(pastes, p)
	}
	return pastes, nil
}

func (r *GormPasteRepository) FindByCode(code string) (*domain.Paste, error) {
	var model pasteModel
	err := r.db.Where("code = ?", code).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&model)
}
