package config

import (
	"log"
	"os"
	"strconv"

	sharedDatabases "paste-bin-go/src/shared/infra/databases"
)

type Config struct {
	Redis *sharedDatabases.RedisDatabase
}

func New() *Config {
	redisDB, err := sharedDatabases.NewRedisDatabase(sharedDatabases.RedisDatabaseOptions{
		Host:     mustEnv("REDIS_HOST"),
		Port:     mustEnv("REDIS_PORT"),
		Username: getEnv("REDIS_USERNAME", ""),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       envInt("REDIS_DB", 0),
	})
	if err != nil {
		log.Fatalf("redis: %v", err)
	}

	return &Config{Redis: redisDB}
}

func (c *Config) Close() {
	c.Redis.Close()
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
