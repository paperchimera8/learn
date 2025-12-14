package websocket

type TaskUpdated struct {
	Type string `json:"type"`
	Task struct {
		ID        string `json:"id"`
		Status    string `json:"status"`
		Progress  int    `json:"progress"`
		UpdatedAt string `json:"updated_at"`
	} `json:"task"`
}
