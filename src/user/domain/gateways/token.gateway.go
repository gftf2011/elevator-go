package gateways

import "paste-bin-go/src/user/domain"

type TokenClaims struct {
	UserID   string
	Nickname string
	Email    string
}

type TokenGateway interface {
	Generate(user *domain.User) (string, error)
	Verify(token string) (*TokenClaims, error)
}
