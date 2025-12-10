package metrics

import (
	"encoding/json"
	"net/http"
	"time"
)

func (m *Metrics) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	taskCount, _ := m.GetTaskCount()
	avgTime, _ := m.GetAvgReqTime()
	wsActive, _ := m.GetActiveWS()
	resp := map[string]interface{}{
		"task_count":        taskCount,
		"avg_request_ms":    avgTime,
		"active_websockets": wsActive,
		"timestamp":         time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
