package usermain

import (
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userGateways "paste-bin-go/src/user/domain/gateways"
	userControllers "paste-bin-go/src/user/presentation/controllers"
)

func NewController(
	uow sharedPorts.UnitOfWork,
	tokenGateway userGateways.TokenGateway,
) *userControllers.UserController {
	return userControllers.NewUserController(uow, tokenGateway)
}
