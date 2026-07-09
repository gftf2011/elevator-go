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
	ID             uuid.UUID  `gorm:"column:id;type:uuid;primaryKey"`
	UserID         string     `gorm:"column:user_id"`
	Code           string     `gorm:"column:code;primaryKey"`
	Title          *string    `gorm:"column:title"`
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime:false"`
	ExpirationType int        `gorm:"column:expiration_type"`
	Exposure       int        `gorm:"column:exposure"`
	Folder         *string    `gorm:"column:folder"`
	Password       *string    `gorm:"column:password"`
	Salt           *string    `gorm:"column:salt"`
	Tags           *string    `gorm:"column:tags"`
	ExpiresAt      *time.Time `gorm:"column:expires_at"`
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
			expires_at      TIMESTAMPTZ,
			PRIMARY KEY (id, code)
		);
	`).Error; err != nil {
		return err
	}

	if err := db.Exec(`ALTER TABLE pastes ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ`).Error; err != nil {
		return err
	}

	// Backfill expires_at for rows written before the column existed, so the
	// public listing query can filter expired pastes in SQL instead of loading
	// every row to evaluate IsExpired() in application code.
	if err := db.Exec(`
		UPDATE pastes SET expires_at = CASE expiration_type
			WHEN 1 THEN created_at + INTERVAL '10 minutes'
			WHEN 2 THEN created_at + INTERVAL '1 hour'
			WHEN 3 THEN created_at + INTERVAL '1 day'
			WHEN 4 THEN created_at + INTERVAL '7 days'
			WHEN 5 THEN created_at + INTERVAL '14 days'
			WHEN 6 THEN created_at + INTERVAL '30 days'
			WHEN 7 THEN created_at + INTERVAL '60 days'
			WHEN 8 THEN created_at + INTERVAL '180 days'
			WHEN 9 THEN created_at + INTERVAL '365 days'
			ELSE NULL
		END
		WHERE expires_at IS NULL AND expiration_type <> 0;
	`).Error; err != nil {
		return err
	}

	// pg_trgm backs the GIN index below so title ILIKE '%term%' can use an index
	// scan instead of filtering every exposure-matched row.
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS pg_trgm`).Error; err != nil {
		return err
	}

	silentDB := db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	for _, ddl := range []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS pastes_code_idx ON pastes (code)`,
		`CREATE INDEX IF NOT EXISTS pastes_user_id_idx ON pastes (user_id)`,
		`CREATE INDEX IF NOT EXISTS pastes_exposure_created_at_idx ON pastes (exposure, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS pastes_title_trgm_idx ON pastes USING gin (title gin_trgm_ops)`,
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
		ExpiresAt:      paste.ExpiresAt,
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

func (r *GormPasteRepository) FindPublic(limit, offset int, titleSearch string) ([]*domain.Paste, error) {
	var models []pasteModel
	query := r.db.
		Where("exposure = ? AND (expires_at IS NULL OR expires_at > ?)", int(domain.PUBLIC), time.Now())
	query = withTitleSearch(query, titleSearch)
	if err := query.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&models).Error; err != nil {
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

func (r *GormPasteRepository) CountPublic(titleSearch string) (int64, error) {
	var count int64
	query := r.db.Model(&pasteModel{}).
		Where("exposure = ? AND (expires_at IS NULL OR expires_at > ?)", int(domain.PUBLIC), time.Now())
	query = withTitleSearch(query, titleSearch)
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func withTitleSearch(query *gorm.DB, titleSearch string) *gorm.DB {
	if titleSearch == "" {
		return query
	}
	return query.Where("title ILIKE ?", "%"+titleSearch+"%")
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
