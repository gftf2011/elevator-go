package main

import (
	"context"
	"log"
	"os"
	"strconv"

	mainConfig "paste-bin-go/src/main/batch/config"
	mainPaste "paste-bin-go/src/paste/main"
)

func main() {
	db := mainConfig.New()
	defer db.Close()

	max := mustEnvInt64("BATCH_MAX")
	chunkSize := mustEnvInt64("BATCH_CHUNK_SIZE")

	batch := mainPaste.NewSeedPasteCodeBatch(max, chunkSize, db.Redis.Client)

	if err := batch.Run(context.Background()); err != nil {
		log.Fatalf("batch: %v", err)
	}

	log.Println("batch completed successfully")
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing required env var: %s", key)
	}
	return v
}

func mustEnvInt64(key string) int64 {
	v := mustEnv(key)
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		log.Fatalf("env var %s must be an integer: %v", key, err)
	}
	return n
}
