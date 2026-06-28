package pastemain

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/redis/go-redis/v9"

	infraPasteGateway "paste-bin-go/src/paste/infra/gateways/paste"
	infraPasteStorage "paste-bin-go/src/paste/infra/gateways/pasteStorage"
	pasteBatches "paste-bin-go/src/paste/presentation/batches"
	pasteControllers "paste-bin-go/src/paste/presentation/controllers"
	pasteUsecases "paste-bin-go/src/paste/usecases"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	sharedPorts "paste-bin-go/src/shared/usecases/ports"
)

func NewController(
	uow sharedPorts.UnitOfWork,
	redisClient *redis.Client,
	s3Client *s3.Client,
	s3PresignClient *s3.PresignClient,
	bucketName string,
	internalEndpoint string,
	mediator sharedEvents.EventMediator,
) *pasteControllers.PasteController {
	pasteGateway := infraPasteGateway.NewRedisPasteGateway(redisClient)
	storageGateway := infraPasteStorage.NewS3PasteStorageGateway(s3Client, s3PresignClient, bucketName, internalEndpoint)

	return pasteControllers.NewPasteController(uow, pasteGateway, storageGateway, mediator)
}

func NewCleanupOrphanedPasteUrlsBatch(
	maxAge time.Duration,
	uow sharedPorts.UnitOfWork,
) *pasteBatches.CleanupOrphanedPasteUrlsBatch {
	return pasteBatches.NewCleanupOrphanedPasteUrlsBatch(
		maxAge,
		pasteUsecases.NewCleanupOrphanedPasteUrlsUseCase(uow),
	)
}

func NewSeedPasteCodeBatch(
	max int64,
	chunkSize int64,
	redisClient *redis.Client,
) *pasteBatches.SeedPasteCodeBatch {
	pasteGateway := infraPasteGateway.NewRedisPasteGateway(redisClient)

	return pasteBatches.NewSeedPasteCodeBatch(
		max,
		chunkSize,
		pasteUsecases.NewGetPasteCodeCounterUseCase(pasteGateway),
		pasteUsecases.NewGeneratePasteCodesUseCase(),
		pasteUsecases.NewSavePasteCodesUseCase(pasteGateway),
		pasteUsecases.NewSavePasteCodeCounterUseCase(pasteGateway),
	)
}
