package databases

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type RedisDatabase struct {
	Client *redis.Client
}

type RedisDatabaseOptions struct {
	Host     string
	Port     string
	Username string
	Password string
	DB       int
}

func NewRedisDatabase(opts RedisDatabaseOptions) (*RedisDatabase, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", opts.Host, opts.Port),
		Username: opts.Username,
		Password: opts.Password,
		DB:       opts.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisDatabase{Client: client}, nil
}

func (r *RedisDatabase) Close() error {
	return r.Client.Close()
}
