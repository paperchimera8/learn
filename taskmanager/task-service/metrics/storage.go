package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Storage собирает метрики приложения через Prometheus
type Storage struct {
	// Repository метрики
	metricsTotal    prometheus.Counter
	metricsDuration prometheus.Histogram
	metricsCounter  *prometheus.CounterVec
	metricsErrors   prometheus.Counter

	// HTTP метрики
	httpRequestDuration prometheus.Histogram
	httpRequestsTotal   prometheus.Counter

	// WebSocket метрики
	wsActiveConnections prometheus.Gauge

	// Task метрики (в памяти для дополнительной статистики)
	mu              sync.RWMutex
	totalTasks      int
	completedTasks  int
	pendingTasks    int
	processingTimes []time.Duration
	wsConnections   int // Храним счетчик в памяти для GetStats
}

var (
	// GlobalStorage - глобальный экземпляр хранилища метрик
	GlobalStorage *Storage
	Once          sync.Once
)

// InitStorage инициализирует Prometheus метрики (вызывается один раз)
func InitStorage() *Storage {
	Once.Do(func() {
		GlobalStorage = &Storage{
			// Repository операции
			metricsTotal: promauto.NewCounter(prometheus.CounterOpts{
				Name: "taskmanager_repository_operations_total",
				Help: "Total number of repository operations",
			}),
			metricsDuration: promauto.NewHistogram(prometheus.HistogramOpts{
				Name:    "taskmanager_repository_duration_milliseconds",
				Help:    "Duration of repository operations in milliseconds",
				Buckets: prometheus.LinearBuckets(0, 5, 20), // 0-100ms в шагах по 5ms
			}),
			metricsCounter: promauto.NewCounterVec(
				prometheus.CounterOpts{
					Name: "taskmanager_repository_operations_by_type_total",
					Help: "Repository operations by type",
				},
				[]string{"operation"},
			),
			metricsErrors: promauto.NewCounter(prometheus.CounterOpts{
				Name: "taskmanager_repository_errors_total",
				Help: "Total number of repository errors",
			}),

			// HTTP запросы
			httpRequestDuration: promauto.NewHistogram(prometheus.HistogramOpts{
				Name:    "taskmanager_http_request_duration_milliseconds",
				Help:    "Duration of HTTP requests in milliseconds",
				Buckets: prometheus.LinearBuckets(0, 10, 20), // 0-200ms
			}),
			httpRequestsTotal: promauto.NewCounter(prometheus.CounterOpts{
				Name: "taskmanager_http_requests_total",
				Help: "Total number of HTTP requests",
			}),

			// WebSocket соединения
			wsActiveConnections: promauto.NewGauge(prometheus.GaugeOpts{
				Name: "taskmanager_websocket_active_connections",
				Help: "Number of active WebSocket connections",
			}),

			// Инициализация массива для времени обработки
			processingTimes: make([]time.Duration, 0, 1000),
		}
	})
	return GlobalStorage
}

// WriteMetrics записывает метрику операции repository
func (c *Storage) WriteRepoMetrics(operation string, duration time.Duration, err error) {
	c.metricsTotal.Inc()
	c.metricsDuration.Observe(float64(duration.Milliseconds()))
	c.metricsCounter.WithLabelValues(operation).Inc()

	if err != nil {
		c.metricsErrors.Inc()
	}
}

// RecordHTTPRequest записывает метрику HTTP запроса
func (c *Storage) WriteHTTPMetricst(duration time.Duration) {
	c.httpRequestsTotal.Inc()
	c.httpRequestDuration.Observe(float64(duration.Milliseconds()))
}

// WSConnected увеличивает счётчик WebSocket соединений
func (c *Storage) WSConnected() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wsConnections++
	c.wsActiveConnections.Inc()
}

// WSDisconnected уменьшает счётчик WebSocket соединений
func (s *Storage) WSDisconnected() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wsConnections--
	s.wsActiveConnections.Dec()
}

// RecordTaskProcessingTime записывает время обработки задачи для расчета среднего
func (c *Storage) RecordTaskProcessingTime(duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Ограничиваем размер массива (храним последние 1000 записей)
	if len(c.processingTimes) >= 1000 {
		c.processingTimes = c.processingTimes[1:]
	}
	c.processingTimes = append(c.processingTimes, duration)
}

// GetStats возвращает статистику для JSON endpoint
func (c *Storage) GetStats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Вычисляем среднее время обработки
	var avgProcessingTime float64
	if len(c.processingTimes) > 0 {
		var sum time.Duration
		for _, t := range c.processingTimes {
			sum += t
		}
		avgProcessingTime = float64(sum.Milliseconds()) / float64(len(c.processingTimes))
	}

	return map[string]interface{}{
		"tasks": map[string]interface{}{
			"total":                    c.totalTasks,
			"completed":                c.completedTasks,
			"pending":                  c.pendingTasks,
			"avg_processing_time_ms":   avgProcessingTime,
			"processing_samples_count": len(c.processingTimes),
		},
		"websocket": map[string]interface{}{
			"active_connections": c.wsConnections,
		},
	}
}
