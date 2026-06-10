package ports

import (
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type UnitOfWork interface {
	PasteRepository() pasteRepositories.PasteRepository
	PasteUrlRepository() pasteRepositories.PasteUrlRepository
	UserRepository() userRepositories.UserRepository
	Do(fn func(uow UnitOfWork) error) error
}
