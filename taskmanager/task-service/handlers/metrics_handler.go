package handlers

import (
	"encoding/json"
	"net/http"

	"task-service/metrics"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsHandler - обработчик для метрик
type MetricsHandler struct {
	storage *metrics.Storage
}

// NewMetricsHandler создаёт новый обработчик метрик
func NewMetricsHandler(storage *metrics.Storage) *MetricsHandler {
	return &MetricsHandler{
		storage: storage,
	}
}

// PrometheusHandler возвращает стандартный Prometheus HTTP handler
// Используется для scraping метрик Prometheus сервером
// Endpoint: GET /metrics
func (h *MetricsHandler) PrometheusHandler() http.Handler {
	return promhttp.Handler()
}

// JSONHandler возвращает метрики в JSON формате
// Endpoint: GET /metrics/json
func (h *MetricsHandler) JSONHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	stats := h.storage.GetStats()
	json.NewEncoder(w).Encode(stats)
}
