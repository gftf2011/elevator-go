package usecase

import (
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userDomain "paste-bin-go/src/user/domain"
	userGateways "paste-bin-go/src/user/domain/gateways"
	userRepositories "paste-bin-go/src/user/domain/repositories"
)

type mockUserRepository struct {
	existing *userDomain.User
	findErr  error
	saveErr  error
}

func (m *mockUserRepository) Save(_ *userDomain.User) error                  { return m.saveErr }
func (m *mockUserRepository) FindById(_ string) (*userDomain.User, error)    { return nil, nil }
func (m *mockUserRepository) FindByEmail(_ string) (*userDomain.User, error) { return m.existing, m.findErr }

type mockTokenGateway struct {
	token string
	err   error
}

func (m *mockTokenGateway) Generate(_ *userDomain.User) (string, error)  { return m.token, m.err }
func (m *mockTokenGateway) Verify(_ string) (*userGateways.TokenClaims, error) { return nil, nil }

type mockUnitOfWork struct {
	userRepo *mockUserRepository
}

func (m *mockUnitOfWork) PasteRepository() pasteRepositories.PasteRepository       { return nil }
func (m *mockUnitOfWork) PasteUrlRepository() pasteRepositories.PasteUrlRepository { return nil }
func (m *mockUnitOfWork) UserRepository() userRepositories.UserRepository           { return m.userRepo }
func (m *mockUnitOfWork) Do(fn func(sharedPorts.UnitOfWork) error) error            { return fn(m) }
