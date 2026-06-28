package config

import (
	"log"
	"os"
	"strconv"

	sharedDatabases "paste-bin-go/src/shared/infra/databases"
)

type Config struct {
	Postgres    *sharedDatabases.GormDatabase
	Redis       *sharedDatabases.RedisDatabase
	PastesCache *sharedDatabases.RedisDatabase
}

func New() *Config {
	gormDB, err := sharedDatabases.NewGormDatabase(sharedDatabases.GormDatabaseOptions{
		Host:         mustEnv("DB_HOST"),
		Port:         mustEnv("DB_PORT"),
		User:         mustEnv("DB_USER"),
		Password:     mustEnv("DB_PASSWORD"),
		DBName:       mustEnv("DB_NAME"),
		SSLMode:      getEnv("DB_SSL_MODE", "disable"),
		MaxOpenConns: envInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns: envInt("DB_MAX_IDLE_CONNS", 10),
	})
	if err != nil {
		log.Fatalf("database: %v", err)
	}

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

	pastesCacheDB, err := sharedDatabases.NewRedisDatabase(sharedDatabases.RedisDatabaseOptions{
		Host:     mustEnv("REDIS_PASTES_CACHE_HOST"),
		Port:     mustEnv("REDIS_PASTES_CACHE_PORT"),
		Username: getEnv("REDIS_PASTES_CACHE_USERNAME", ""),
		Password: getEnv("REDIS_PASTES_CACHE_PASSWORD", ""),
	})
	if err != nil {
		log.Fatalf("redis pastes cache: %v", err)
	}

	return &Config{
		Postgres:    gormDB,
		Redis:       redisDB,
		PastesCache: pastesCacheDB,
	}
}

func (c *Config) Close() {
	c.Postgres.Close()
	c.Redis.Close()
	c.PastesCache.Close()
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
