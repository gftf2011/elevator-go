package repositories

import "paste-bin-go/src/user/domain"

type UserRepository interface {
	FindById(id string) (*domain.User, error)
}
