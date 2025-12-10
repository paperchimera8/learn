package models

import (
	"github.com/redis/go-redis/v9"
)

type Metrics struct {
	Redis *redis.Client
}
