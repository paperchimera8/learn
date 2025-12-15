package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "task-service/grpc/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Подключаемся к gRPC Task API
	conn, err := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewTaskServiceClient(conn)

	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("🧪 Тестирование gRPC Task Service API")
	fmt.Println("═══════════════════════════════════════════════════════")

	// ═══════════════════════════════════════════════════════════
	// ТЕСТ 1: CreateTask
	// ═══════════════════════════════════════════════════════════
	fmt.Println("\n📝 ТЕСТ 1: CreateTask")
	fmt.Println("---------------------------------------------------")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	createResp, err := client.CreateTask(ctx, &pb.CreateTaskRequest{
		Title:       "gRPC Test Task",
		Description: "Создано через gRPC API",
		UserId:      12,
	})

	if err != nil {
		log.Fatalf("❌ CreateTask failed: %v", err)
	}

	taskID := createResp.Task.Id
	fmt.Printf("✅ Задача создана:\n")
	fmt.Printf("   ID:          %d\n", taskID)
	fmt.Printf("   Title:       %s\n", createResp.Task.Title)
	fmt.Printf("   Description: %s\n", createResp.Task.Description)
	fmt.Printf("   Status:      %s\n", createResp.Task.Status)
	fmt.Printf("   UserID:      %d\n", createResp.Task.UserId)

	// ═══════════════════════════════════════════════════════════
	// ТЕСТ 2: GetTask
	// ═══════════════════════════════════════════════════════════
	fmt.Println("\n🔍 ТЕСТ 2: GetTask")
	fmt.Println("---------------------------------------------------")

	getResp, err := client.GetTask(ctx, &pb.GetTaskRequest{
		Id:     taskID,
		UserId: 12,
	})

	if err != nil {
		log.Fatalf("❌ GetTask failed: %v", err)
	}

	fmt.Printf("✅ Задача получена:\n")
	fmt.Printf("   ID:          %d\n", getResp.Task.Id)
	fmt.Printf("   Title:       %s\n", getResp.Task.Title)
	fmt.Printf("   Description: %s\n", getResp.Task.Description)
	fmt.Printf("   Status:      %s\n", getResp.Task.Status)

	// ═══════════════════════════════════════════════════════════
	// ТЕСТ 3: ListTasks
	// ═══════════════════════════════════════════════════════════
	fmt.Println("\n📋 ТЕСТ 3: ListTasks")
	fmt.Println("---------------------------------------------------")

	listResp, err := client.ListTasks(ctx, &pb.ListTasksRequest{
		UserId: 12,
	})

	if err != nil {
		log.Fatalf("❌ ListTasks failed: %v", err)
	}

	fmt.Printf("✅ Найдено задач: %d\n\n", len(listResp.Tasks))
	
	// Показываем последние 5 задач
	start := len(listResp.Tasks) - 5
	if start < 0 {
		start = 0
	}

	for i, task := range listResp.Tasks[start:] {
		fmt.Printf("   %d. [%d] %s - %s\n", i+1, task.Id, task.Title, task.Status)
	}

	fmt.Println("\n═══════════════════════════════════════════════════════")
	fmt.Println("✅ Все тесты пройдены успешно!")
	fmt.Println("═══════════════════════════════════════════════════════")
}

