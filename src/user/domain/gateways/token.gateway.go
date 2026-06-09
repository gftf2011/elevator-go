package gateways

import "paste-bin-go/src/user/domain"

type TokenGateway interface {
	Generate(user *domain.User) (string, error)
}
