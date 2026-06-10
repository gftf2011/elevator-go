package ports

import pasteRepositories "paste-bin-go/src/paste/domain/repositories"

type PasteUnitOfWork interface {
	PasteRepository() pasteRepositories.PasteRepository
	PasteUrlRepository() pasteRepositories.PasteUrlRepository
	Do(fn func(uow PasteUnitOfWork) error) error
}
