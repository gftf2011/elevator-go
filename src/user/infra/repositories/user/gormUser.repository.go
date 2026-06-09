package user

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"paste-bin-go/src/user/domain"
)

type userModel struct {
	ID        string    `gorm:"column:id;primaryKey"`
	Nickname  string    `gorm:"column:nickname;uniqueIndex"`
	Email     string    `gorm:"column:email;uniqueIndex"`
	Password  string    `gorm:"column:password"`
	Salt      string    `gorm:"column:salt"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (userModel) TableName() string { return "users" }

func MigrateUserTable(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id         VARCHAR     NOT NULL,
			nickname   VARCHAR     NOT NULL UNIQUE,
			email      VARCHAR     NOT NULL UNIQUE,
			password   VARCHAR     NOT NULL,
			salt       VARCHAR     NOT NULL,
			created_at TIMESTAMPTZ NOT NULL,
			PRIMARY KEY (id)
		);
	`).Error; err != nil {
		return err
	}

	return db.Exec(`
		CREATE INDEX IF NOT EXISTS users_email_idx ON users (email);
	`).Error
}

func toModel(u *domain.User) *userModel {
	return &userModel{
		ID:        u.ID,
		Nickname:  u.Nickname,
		Email:     u.Email,
		Password:  u.Password,
		Salt:      u.Salt,
		CreatedAt: u.CreatedAt,
	}
}

func toDomain(m *userModel) (*domain.User, error) {
	return domain.User{}.Existing(
		m.ID,
		m.Nickname,
		m.Email,
		m.Password,
		m.Salt,
		m.CreatedAt,
	)
}

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) Save(user *domain.User) error {
	return r.db.Create(toModel(user)).Error
}

func (r *GormUserRepository) FindById(id string) (*domain.User, error) {
	var model userModel
	err := r.db.Where("id = ?", id).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&model)
}

func (r *GormUserRepository) FindByEmail(email string) (*domain.User, error) {
	var model userModel
	err := r.db.Where("email = ?", email).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&model)
}

