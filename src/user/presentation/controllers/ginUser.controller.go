package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
	userGateways "paste-bin-go/src/user/domain/gateways"
	usecase "paste-bin-go/src/user/usecase"
)

type UserController struct {
	signUpUseCase *usecase.SignUpUseCase
	signInUseCase *usecase.SignInUseCase
}

func NewUserController(
	uow sharedPorts.UnitOfWork,
	tokenGateway userGateways.TokenGateway,
) *UserController {
	return &UserController{
		signUpUseCase: usecase.NewSignUpUseCase(uow, tokenGateway),
		signInUseCase: usecase.NewSignInUseCase(uow, tokenGateway),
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

type signInRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (c *UserController) SignIn(ctx *gin.Context) {
	var req signInRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.signInUseCase.Execute(usecase.SignInInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": output.Token})
}

func (c *UserController) RegisterRoutes(router *gin.RouterGroup) {
	v1 := router.Group("/v1")
	v1.POST("/sign-up", c.SignUp)
	v1.POST("/sign-in", c.SignIn)
}

var statusMap = map[sharedErrors.Code]int{
	sharedErrors.Conflict:     http.StatusConflict,
	sharedErrors.NotFound:     http.StatusNotFound,
	sharedErrors.Unauthorized: http.StatusUnauthorized,
	sharedErrors.Validation:   http.StatusUnprocessableEntity,
}

func writeUseCaseError(ctx *gin.Context, err error) {
	var ucErr *sharedErrors.UseCaseError
	if errors.As(err, &ucErr) {
		if status, ok := statusMap[ucErr.Code]; ok {
			ctx.JSON(status, gin.H{"error": ucErr.Message})
			return
		}
	}
	ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
}
