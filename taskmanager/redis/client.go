package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Metrics struct {
	Redis *redis.Client
}

func newRedisClient() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	return rdb
}

func newMetricsClient(rdb *redis.Client) *Metrics {
	return &Metrics{Redis: rdb}
}
