package repositories

import "paste-bin-go/src/user/domain"

type UserRepository interface {
	Save(user *domain.User) error
	FindById(id string) (*domain.User, error)
	FindByEmail(email string) (*domain.User, error)
}
