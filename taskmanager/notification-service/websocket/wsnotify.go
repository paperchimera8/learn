package websocket

import (
	"encoding/json"
	"time"
)

func StartNotify() {
	for event := range TaskChan {
		msg := map[string]interface{}{
			"type": "task.updated",
			"task": map[string]interface{}{
				"id":        event.TaskID,
				"status":    event.Status,
				"progress":  event.Progress,
				"timestamp": time.Now().UTC(),
			},
		}
		jsonBytes, _ := json.Marshal(msg)
		SendToUser(event.UserID, string(jsonBytes))
	}
}
