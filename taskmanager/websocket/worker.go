package websocket

func WorkerUpdateTask(userID string, taskID int, status string) {
    // Отправляем событие в очередь
    TaskChan <- TaskEvent{
        UserID:   userID,
        TaskID:   taskID,
        Status:   status,
        Progress: 100, // Задача завершена = 100%
    }
}