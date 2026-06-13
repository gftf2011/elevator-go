package usermain

import (
	"time"

	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	infraTokenGateway "paste-bin-go/src/user/infra/gateways/token"
	userControllers "paste-bin-go/src/user/presentation/controllers"
)

func NewController(
	uow sharedPorts.UnitOfWork,
	jwtSecret string,
	jwtExpiration time.Duration,
) *userControllers.UserController {
	tokenGateway := infraTokenGateway.NewJWTGateway(jwtSecret, jwtExpiration)

	return userControllers.NewUserController(uow, tokenGateway)
}
