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
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime:false;primaryKey"`
	ExpirationType int       `gorm:"column:expiration_type"`
	Exposure       int       `gorm:"column:exposure;primaryKey"`
	Folder         *string   `gorm:"column:folder"`
	Password       *string   `gorm:"column:password"`
	Salt           *string   `gorm:"column:salt"`
	Tags           *string   `gorm:"column:tags"`
}

func (pasteModel) TableName() string { return "pastes" }

var exposurePartitions = []struct {
	name  string
	value int
}{
	{"public", 0},
	{"private", 1},
	{"unlisted", 2},
}

func beginningOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func partitionExists(db *gorm.DB, name string) (bool, error) {
	var exists bool
	err := db.Raw(
		`SELECT EXISTS (SELECT 1 FROM pg_class WHERE relname = ?)`,
		name,
	).Scan(&exists).Error
	return exists, err
}

func createMonthPartition(db *gorm.DB, exposureName string, month time.Time) error {
	partName := fmt.Sprintf("pastes_%s_p%02d%d", exposureName, month.Month(), month.Year())

	exists, err := partitionExists(db, partName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	next := month.AddDate(0, 1, 0)
	return db.Exec(fmt.Sprintf(`
		CREATE TABLE %s
			PARTITION OF pastes_%s
			FOR VALUES FROM ('%s') TO ('%s');
	`, partName, exposureName, month.Format("2006-01-02"), next.Format("2006-01-02"))).Error
}

func EnsureMonthPartitions(db *gorm.DB) error {
	now := time.Now()
	months := []time.Time{
		beginningOfMonth(now),
		beginningOfMonth(now.AddDate(0, 1, 0)),
	}

	for _, e := range exposurePartitions {
		for _, m := range months {
			if err := createMonthPartition(db, e.name, m); err != nil {
				return err
			}
		}
	}

	return nil
}

func MigratePasteTable(db *gorm.DB) error {
	err := db.Exec(`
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
			PRIMARY KEY (id, exposure, created_at)
		) PARTITION BY LIST (exposure);
	`).Error
	if err != nil {
		return err
	}

	start := beginningOfMonth(time.Now().AddDate(-1, 0, 0))
	end := beginningOfMonth(time.Now().AddDate(1, 0, 0))

	for _, e := range exposurePartitions {
		if err := db.Exec(fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS pastes_%s
				PARTITION OF pastes FOR VALUES IN (%d)
				PARTITION BY RANGE (created_at);
		`, e.name, e.value)).Error; err != nil {
			return err
		}

		for m := start; !m.After(end); m = m.AddDate(0, 1, 0) {
			if err := createMonthPartition(db, e.name, m); err != nil {
				return err
			}
		}

		if err := db.Exec(fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS pastes_%s_default
				PARTITION OF pastes_%s DEFAULT;
		`, e.name, e.name)).Error; err != nil {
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

func (r *GormPasteRepository) FindById(id string, exposure *domain.EXPOSURE, from *time.Time) (*domain.Paste, error) {
	exposureVal := domain.PUBLIC
	if exposure != nil {
		exposureVal = *exposure
	}

	now := time.Now()
	start := beginningOfMonth(now.AddDate(0, -1, 0))
	if from != nil {
		start = *from
	}

	var model pasteModel
	err := r.db.Where(
		"id = ? AND exposure = ? AND created_at >= ? AND created_at <= ?",
		id, int(exposureVal), start, now,
	).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&model)
}
