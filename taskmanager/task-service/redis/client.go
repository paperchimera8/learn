package redis

import (
	"github.com/redis/go-redis/v9"
)

// InitRedis инициализирует и возвращает Redis клиент
func InitRedis() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	return client
}
