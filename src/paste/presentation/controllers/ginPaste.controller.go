package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	"paste-bin-go/src/paste/usecases"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

type PasteController struct {
	createPasteUseCase           *usecases.CreatePasteUseCase
	createSignedUploadUrlUseCase *usecases.CreateSignedUploadUrlUseCase
}

func NewPasteController(
	uow sharedPorts.UnitOfWork,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
	mediator sharedEvents.EventMediator,
) *PasteController {
	return &PasteController{
		createPasteUseCase: usecases.NewCreatePasteUseCase(
			uow, storageGateway, mediator,
		),
		createSignedUploadUrlUseCase: usecases.NewCreateSignedUploadUrlUseCase(
			uow, pasteGateway, storageGateway,
		),
	}
}

type createSignedUploadUrlRequest struct {
	ExpirationSeconds int64 `json:"expiration_seconds" binding:"required,min=1"`
}

type createPasteRequest struct {
	Code           string                     `json:"code" binding:"required"`
	Title          *string                    `json:"title"`
	ExpirationType pasteEnums.EXPIRATION_TYPE `json:"expiration_type"`
	Exposure       pasteDomain.EXPOSURE       `json:"exposure"`
	Folder         *string                    `json:"folder"`
	Password       *string                    `json:"password"`
	Tags           *[]string                  `json:"tags"`
}

func (c *PasteController) CreateSignedUploadUrl(ctx *gin.Context) {
	userID := ctx.GetString("userID")

	var req createSignedUploadUrlRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.createSignedUploadUrlUseCase.Execute(usecases.CreateSignedUploadUrlInput{
		UserID:     userID,
		Expiration: time.Duration(req.ExpirationSeconds) * time.Second,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"code":       output.Code,
		"signed_url": output.SignedUrl,
	})
}

func (c *PasteController) CreatePaste(ctx *gin.Context) {
	userID := ctx.GetString("userID")

	var req createPasteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.createPasteUseCase.Execute(usecases.CreatePasteInput{
		Code:           req.Code,
		UserID:         userID,
		Title:          req.Title,
		ExpirationType: req.ExpirationType,
		Exposure:       req.Exposure,
		Folder:         req.Folder,
		Password:       req.Password,
		Tags:           req.Tags,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, output.Paste)
}

func (c *PasteController) RegisterRoutes(router *gin.RouterGroup, middlewares ...gin.HandlerFunc) {
	v1 := router.Group("/v1/paste", middlewares...)
	v1.POST("create/upload-url", c.CreateSignedUploadUrl)
	v1.POST("create", c.CreatePaste)
}

var notFoundMessages = map[string]bool{
	"user not found":      true,
	"paste url not found": true,
}

func writeUseCaseError(ctx *gin.Context, err error) {
	if notFoundMessages[err.Error()] {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
}
