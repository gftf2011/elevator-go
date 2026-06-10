package uow

import (
	"gorm.io/gorm"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	infraPaste "paste-bin-go/src/paste/infra/repositories/paste"
	infraPasteUrl "paste-bin-go/src/paste/infra/repositories/pasteUrl"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userRepositories "paste-bin-go/src/user/domain/repositories"
	infraUser "paste-bin-go/src/user/infra/repositories/user"
)

type GormUnitOfWork struct {
	db *gorm.DB
}

func NewGormUnitOfWork(db *gorm.DB) *GormUnitOfWork {
	return &GormUnitOfWork{db: db}
}

func (u *GormUnitOfWork) PasteRepository() pasteRepositories.PasteRepository {
	return infraPaste.NewGormPasteRepository(u.db)
}

func (u *GormUnitOfWork) PasteUrlRepository() pasteRepositories.PasteUrlRepository {
	return infraPasteUrl.NewGormPasteUrlRepository(u.db)
}

func (u *GormUnitOfWork) UserRepository() userRepositories.UserRepository {
	return infraUser.NewGormUserRepository(u.db)
}

func (u *GormUnitOfWork) Do(fn func(sharedPorts.UnitOfWork) error) error {
	return u.db.Transaction(func(tx *gorm.DB) error {
		return fn(&GormUnitOfWork{db: tx})
	})
}
