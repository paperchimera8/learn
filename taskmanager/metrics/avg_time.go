package metrics

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Metrics struct {
	Redis *redis.Client
}

func (m *Metrics) Measure(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		duration := time.Since(start).Milliseconds()
		m.Redis.LPush(ctx, "metrics:req_time_ms", duration)
		m.Redis.LTrim(ctx, "metrics:req_time_ms", 0, 999)

	})
}

func (m *Metrics) GetAvgReqTime() (float64, error) {
	times, err := m.Redis.LRange(ctx, "metrics:req_time_ms", 0, -1).Result()
	if err != nil {
		return 0, err
	}
	var sum float64
	for _, t := range times {
		v, _ := strconv.Atoi(t)
		sum += float64(v)
	}
	return sum / float64(len(times)), nil
}
