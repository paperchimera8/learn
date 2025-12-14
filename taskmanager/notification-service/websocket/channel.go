package websocket

var TaskChan = make(chan TaskEvent)

type TaskEvent struct {
	UserID   string
	TaskID   int
	Status   string
	Progress int
}
