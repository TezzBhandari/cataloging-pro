package redis

import (
	"context"
	"fmt"

	"github.com/TejendraSinghBhandari/loksewa/internal/config"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client *redis.Client
}

func NewRedis(cfg *config.RedisConfig) (*Redis, error) {
	opts := &redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	}
	client := redis.NewClient(opts)
	err := client.Ping(context.TODO()).Err()
	if err != nil {
		return nil, fmt.Errorf("redis ping failed, err: %w", err)
	}
	return &Redis{client}, nil
}

func (r *Redis) HealthCheck() error {
	return r.Client.Ping(context.Background()).Err()
}
