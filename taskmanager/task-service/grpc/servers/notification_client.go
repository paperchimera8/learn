package servers

import (
	"context"
	"log"
	"time"

	pb "task-service/grpc/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type NotificationClient struct {
	client pb.NotificationServiceClient
	conn   *grpc.ClientConn
}

func NewNotificationClient(address string) (*NotificationClient, error) {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &NotificationClient{
		client: pb.NewNotificationServiceClient(conn),
		conn:   conn,
	}, nil
}

func (c *NotificationClient) SendTaskUpdate(userID string, taskID int, status string, progress int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.client.ReceiveTaskUpdate(ctx, &pb.TaskUpdateRequest{
		UserId:   userID,
		TaskId:   int32(taskID),
		Status:   status,
		Progress: int32(progress),
	})

	if err != nil {
		log.Printf("Failed to send notification: %v", err)
		return err
	}

	return nil
}

func (c *NotificationClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
