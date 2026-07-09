package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteGateways "paste-bin-go/src/paste/domain/gateways"
	"paste-bin-go/src/paste/usecases"
	sharedErrors "paste-bin-go/src/shared/usecases/errors"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

const maxPageSize = 100

type PasteController struct {
	createPasteUseCase           *usecases.CreatePasteUseCase
	createSignedUploadUrlUseCase *usecases.CreateSignedUploadUrlUseCase
	getPasteUseCase              *usecases.GetPasteUseCase
	getPublicPastesUseCase       *usecases.GetPublicPastesUseCase
	getUserPastesUseCase         *usecases.GetUserPastesUseCase
}

func NewPasteController(
	uow sharedPorts.UnitOfWork,
	pasteGateway pasteGateways.PasteGateway,
	storageGateway pasteGateways.PasteStorageGateway,
) *PasteController {
	return &PasteController{
		createPasteUseCase: usecases.NewCreatePasteUseCase(
			uow, storageGateway,
		),
		createSignedUploadUrlUseCase: usecases.NewCreateSignedUploadUrlUseCase(
			uow, pasteGateway, storageGateway,
		),
		getPasteUseCase:        usecases.NewGetPasteUseCase(uow, storageGateway),
		getPublicPastesUseCase: usecases.NewGetPublicPastesUseCase(uow),
		getUserPastesUseCase:   usecases.NewGetUserPastesUseCase(uow),
	}
}

type createSignedUploadUrlRequest struct {
	ExpirationSeconds int64 `json:"expiration_seconds" binding:"required,min=1,max=86400"`
}

type createPasteRequest struct {
	Code           string                     `json:"code" binding:"required"`
	Title          *string                    `json:"title"`
	ExpirationType pasteEnums.EXPIRATION_TYPE `json:"expiration_type" binding:"min=0,max=9"`
	Exposure       pasteDomain.EXPOSURE       `json:"exposure" binding:"min=0,max=2"`
	Folder         *string                    `json:"folder"`
	Password       *string                    `json:"password"`
	Tags           *[]string                  `json:"tags"`
}

type pasteResponse struct {
	ID             uuid.UUID                  `json:"ID"`
	Code           string                     `json:"Code"`
	UserId         string                     `json:"UserId"`
	Title          *string                    `json:"Title"`
	CreatedAt      time.Time                  `json:"CreatedAt"`
	ExpirationType pasteEnums.EXPIRATION_TYPE `json:"ExpirationType"`
	Exposure       pasteDomain.EXPOSURE       `json:"Exposure"`
	Folder         *string                    `json:"Folder"`
	Tags           *[]string                  `json:"Tags"`
}

func toPasteResponse(p *pasteDomain.Paste) pasteResponse {
	return pasteResponse{
		ID:             p.ID,
		Code:           p.Code,
		UserId:         p.UserId,
		Title:          p.Title,
		CreatedAt:      p.CreatedAt,
		ExpirationType: p.ExpirationType,
		Exposure:       p.Exposure,
		Folder:         p.Folder,
		Tags:           p.Tags,
	}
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
		"code":          output.Code,
		"upload_url":    output.UploadUrl,
		"upload_fields": output.UploadFields,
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

	ctx.JSON(http.StatusCreated, toPasteResponse(output.Paste))
}

func (c *PasteController) GetPastes(ctx *gin.Context) {
	page := queryInt(ctx, "page", 1)
	pageSize := min(queryInt(ctx, "pageSize", 20), maxPageSize)
	search := ctx.Query("search")

	output, err := c.getPublicPastesUseCase.Execute(usecases.GetPublicPastesInput{
		Page:     page,
		PageSize: pageSize,
		Search:   search,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	responses := make([]pasteResponse, len(output.Pastes))
	for i, p := range output.Pastes {
		responses[i] = toPasteResponse(p)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"pastes":     responses,
		"page":       output.Page,
		"pageSize":   output.PageSize,
		"totalItems": output.TotalItems,
		"totalPages": output.TotalPages,
	})
}

func (c *PasteController) GetUserPastes(ctx *gin.Context) {
	userID := ctx.GetString("userID")

	page := queryInt(ctx, "page", 1)
	pageSize := min(queryInt(ctx, "pageSize", 20), maxPageSize)

	output, err := c.getUserPastesUseCase.Execute(usecases.GetUserPastesInput{
		UserID:   userID,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	responses := make([]pasteResponse, len(output.Pastes))
	for i, p := range output.Pastes {
		responses[i] = toPasteResponse(p)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"pastes":     responses,
		"page":       output.Page,
		"pageSize":   output.PageSize,
		"totalItems": output.TotalItems,
		"totalPages": output.TotalPages,
	})
}

func queryInt(ctx *gin.Context, key string, fallback int) int {
	n, err := strconv.Atoi(ctx.Query(key))
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

func (c *PasteController) GetPaste(ctx *gin.Context) {
	code := ctx.Param("code")
	userID := ctx.GetString("userID")

	var password *string
	if p := ctx.GetHeader("X-Paste-Password"); p != "" {
		password = &p
	}

	output, err := c.getPasteUseCase.Execute(usecases.GetPasteInput{
		Code:     code,
		UserID:   userID,
		Password: password,
	})
	if err != nil {
		writeUseCaseError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"paste":        toPasteResponse(output.Paste),
		"download_url": output.DownloadUrl,
	})
}

func (c *PasteController) RegisterRoutes(router *gin.RouterGroup, authMiddleware, optionalAuthMiddleware gin.HandlerFunc) {
	v1 := router.Group("/v1/paste")
	v1.GET("", c.GetPastes)
	v1.GET("me", authMiddleware, c.GetUserPastes)
	v1.POST("create/upload-url", authMiddleware, c.CreateSignedUploadUrl)
	v1.POST("create", authMiddleware, c.CreatePaste)
	v1.GET(":code", optionalAuthMiddleware, c.GetPaste)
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
