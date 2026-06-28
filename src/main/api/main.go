package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	mainConfig "paste-bin-go/src/main/api/config"
	mainPaste "paste-bin-go/src/paste/main"
	mainUser "paste-bin-go/src/user/main"
	infraPasteRepo "paste-bin-go/src/paste/infra/repositories/paste"
	infraPasteUrlRepo "paste-bin-go/src/paste/infra/repositories/pasteUrl"
	infraUserRepo "paste-bin-go/src/user/infra/repositories/user"
	sharedMediator "paste-bin-go/src/shared/infra/mediator"
	sharedUow "paste-bin-go/src/shared/infra/uow"
	sharedMiddleware "paste-bin-go/src/shared/presentation/middleware"
	infraTokenGateway "paste-bin-go/src/user/infra/gateways/token"
)

func main() {
	db := mainConfig.New()
	defer db.Close()

	awsCfg, err := awsConfig.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("aws config: %v", err)
	}
	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	awsPublicCfg, err := awsConfig.LoadDefaultConfig(context.Background(),
		awsConfig.WithBaseEndpoint(mustEnv("AWS_PUBLIC_ENDPOINT_URL")),
	)
	if err != nil {
		log.Fatalf("aws public config: %v", err)
	}
	s3PresignClient := s3.NewPresignClient(s3.NewFromConfig(awsPublicCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	}))

	for _, migrate := range []func(*gorm.DB) error{
		infraUserRepo.MigrateUserTable,
		infraPasteRepo.MigratePasteTable,
		infraPasteUrlRepo.MigratePasteUrlTable,
	} {
		if err := migrate(db.Postgres.DB); err != nil {
			log.Fatalf("migration: %v", err)
		}
	}

	uow := sharedUow.NewGormUnitOfWork(db.Postgres.DB, db.PastesCache.Client)
	mediator := sharedMediator.NewInMemoryMediator()

	jwtSecret := mustEnv("JWT_SECRET")
	jwtIssuer := mustEnv("JWT_ISSUER")
	jwtAudience := mustEnv("JWT_AUDIENCE")
	jwtExpiration := time.Duration(envInt("JWT_EXPIRATION_HOURS", 24)) * time.Hour

	tokenGateway := infraTokenGateway.NewJWTGateway(jwtSecret, jwtExpiration, jwtIssuer, jwtAudience)

	userCtrl := mainUser.NewController(uow, tokenGateway)
	pasteCtrl := mainPaste.NewController(uow, db.Redis.Client, s3Client, s3PresignClient, mustEnv("S3_BUCKET"), mustEnv("AWS_ENDPOINT_URL"), mediator)

	router := gin.New()
	router.Use(gin.Recovery())
	api := router.Group("/api")

	userCtrl.RegisterRoutes(api)
	pasteCtrl.RegisterRoutes(api, sharedMiddleware.Auth(tokenGateway))

	port := getEnv("PORT", "8080")
	log.Printf("server listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing required env var: %s", key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
