package uow

import (
	"gorm.io/gorm"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	infraPaste "paste-bin-go/src/paste/infra/repositories/paste"
	infraPasteUrl "paste-bin-go/src/paste/infra/repositories/pasteUrl"
	"paste-bin-go/src/paste/usecases/ports"
)

type GormPasteUnitOfWork struct {
	db *gorm.DB
}

func NewGormPasteUnitOfWork(db *gorm.DB) *GormPasteUnitOfWork {
	return &GormPasteUnitOfWork{db: db}
}

func (u *GormPasteUnitOfWork) PasteRepository() pasteRepositories.PasteRepository {
	return infraPaste.NewGormPasteRepository(u.db)
}

func (u *GormPasteUnitOfWork) PasteUrlRepository() pasteRepositories.PasteUrlRepository {
	return infraPasteUrl.NewGormPasteUrlRepository(u.db)
}

func (u *GormPasteUnitOfWork) Do(fn func(uow ports.PasteUnitOfWork) error) error {
	return u.db.Transaction(func(tx *gorm.DB) error {
		return fn(&GormPasteUnitOfWork{db: tx})
	})
}
