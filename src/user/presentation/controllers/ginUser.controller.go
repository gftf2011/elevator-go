package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	userGateways "paste-bin-go/src/user/domain/gateways"
	"paste-bin-go/src/user/usecase"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

type UserController struct {
	signUpUseCase *usecase.SignUpUseCase
}

func NewUserController(
	uow sharedPorts.UnitOfWork,
	tokenGateway userGateways.TokenGateway,
) *UserController {
	return &UserController{
		signUpUseCase: usecase.NewSignUpUseCase(uow, tokenGateway),
	}
}

type signUpRequest struct {
	Nickname string `json:"nickname" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (c *UserController) SignUp(ctx *gin.Context) {
	var req signUpRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.signUpUseCase.Execute(usecase.SignUpInput{
		Nickname: req.Nickname,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"token": output.Token})
}

func (c *UserController) RegisterRoutes(router *gin.RouterGroup) {
	v1 := router.Group("/v1")
	v1.POST("/sign-up", c.SignUp)
}

var conflictMessages = map[string]bool{
	"email already in use": true,
}

func writeUseCaseError(ctx *gin.Context, err error) {
	if conflictMessages[err.Error()] {
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
}
