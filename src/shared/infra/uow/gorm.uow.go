package uow

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	infraPaste "paste-bin-go/src/paste/infra/repositories/paste"
	infraPasteUrl "paste-bin-go/src/paste/infra/repositories/pasteUrl"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userRepositories "paste-bin-go/src/user/domain/repositories"
	infraUser "paste-bin-go/src/user/infra/repositories/user"
)

type GormUnitOfWork struct {
	db          *gorm.DB
	redisClient redis.UniversalClient
}

func NewGormUnitOfWork(db *gorm.DB, redisClient redis.UniversalClient) *GormUnitOfWork {
	return &GormUnitOfWork{db: db, redisClient: redisClient}
}

func (u *GormUnitOfWork) PasteRepository() pasteRepositories.PasteRepository {
	inner := infraPaste.NewGormPasteRepository(u.db)
	if u.redisClient != nil {
		return infraPaste.NewCachedPasteRepository(u.redisClient, inner)
	}
	return inner
}

func (u *GormUnitOfWork) PasteUrlRepository() pasteRepositories.PasteUrlRepository {
	return infraPasteUrl.NewGormPasteUrlRepository(u.db)
}

func (u *GormUnitOfWork) UserRepository() userRepositories.UserRepository {
	return infraUser.NewGormUserRepository(u.db)
}

func (u *GormUnitOfWork) Do(fn func(sharedPorts.UnitOfWork) error) error {
	return u.db.Transaction(func(tx *gorm.DB) error {
		// No cache inside write transactions: reads within a tx must reflect
		// in-flight writes, not stale cached data.
		return fn(&GormUnitOfWork{db: tx, redisClient: nil})
	})
}
