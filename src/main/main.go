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

	mainConfig "paste-bin-go/src/main/config"
	mainPaste "paste-bin-go/src/paste/main"
	mainUser "paste-bin-go/src/user/main"
	sharedMediator "paste-bin-go/src/shared/infra/mediator"
	sharedUow "paste-bin-go/src/shared/infra/uow"
	sharedMiddleware "paste-bin-go/src/shared/presentation/middleware"
	infraTokenGateway "paste-bin-go/src/user/infra/gateways/token"
)

func main() {
	db := mainConfig.NewDatabases()
	defer db.Close()

	awsCfg, err := awsConfig.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("aws config: %v", err)
	}
	s3Client := s3.NewFromConfig(awsCfg)

	uow := sharedUow.NewGormUnitOfWork(db.Postgres.DB)
	mediator := sharedMediator.NewInMemoryMediator()

	jwtSecret := mustEnv("JWT_SECRET")
	jwtIssuer := mustEnv("JWT_ISSUER")
	jwtAudience := mustEnv("JWT_AUDIENCE")
	jwtExpiration := time.Duration(envInt("JWT_EXPIRATION_HOURS", 24)) * time.Hour

	tokenGateway := infraTokenGateway.NewJWTGateway(jwtSecret, jwtExpiration, jwtIssuer, jwtAudience)

	userCtrl := mainUser.NewController(uow, tokenGateway)
	pasteCtrl := mainPaste.NewController(uow, db.Redis.Client, s3Client, mustEnv("S3_BUCKET"), mediator)

	router := gin.Default()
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
