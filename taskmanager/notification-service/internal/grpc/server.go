package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	pb "notification-service/pb"
	"notification-service/internal/websocket"
)

type NotificationServer struct {
	pb.UnimplementedNotificationServiceServer
}

func NewNotificationServer() *NotificationServer {
	return &NotificationServer{}
}

// ReceiveTaskUpdate ПОЛУЧАЕТ уведомление от Task Service и отправляет его через WebSocket
func (s *NotificationServer) ReceiveTaskUpdate(ctx context.Context, req *pb.TaskUpdateRequest) (*pb.TaskUpdateResponse, error) {
	log.Printf("📨 Получено уведомление: user=%s, task=%d, status=%s", req.UserId, req.TaskId, req.Status)

	// Формируем сообщение
	msg := map[string]interface{}{
		"type": "task.updated",
		"task": map[string]interface{}{
			"id":        req.TaskId,
			"status":    req.Status,
			"progress":  req.Progress,
			"timestamp": time.Now().UTC(),
		},
	}

	jsonBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshalling message: %v", err)
		return &pb.TaskUpdateResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to marshal message: %v", err),
		}, nil
	}

	// Отправляем через WebSocket
	websocket.SendToUser(req.UserId, string(jsonBytes))

	return &pb.TaskUpdateResponse{
		Success: true,
		Message: "Notification sent",
	}, nil
}
