package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"task-service/handlers"
	"task-service/metrics"
	"task-service/middleware"
	"task-service/pkg/db"
	"task-service/repositories"
	"task-service/services"
	"task-service/workers"

	searchtasks "taskmanager/search_tasks"

	// Два разных gRPC
	pbTask "task-service/grpc/pb"
	grpcServers "task-service/grpc/servers"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Инициализация БД
	db.ConnectDB()

	// Инициализация metrics
	metricsStorage := metrics.InitStorage()

	// Repositories
	userRepo := repositories.NewUserRepository(db.DB)
	baseTaskRepo := repositories.NewTaskRepository(db.DB)
	taskRepo := repositories.NewMetricsTaskRepository(baseTaskRepo, metricsStorage)

	// Services
	authService := services.NewAuthService(userRepo)
	taskService := services.NewTaskService(taskRepo)

	// ═══════════════════════════════════════════════════════════
	// gRPC #1: NOTIFICATION CLIENT (для отправки уведомлений)
	// ═══════════════════════════════════════════════════════════
	notificationAddr := os.Getenv("NOTIFICATION_SERVICE")
	if notificationAddr == "" {
		notificationAddr = "localhost:50051" // для локальной разработки
	}

	notifClient, err := grpcServers.NewNotificationClient(notificationAddr)
	if err != nil {
		log.Printf("Warning: Failed to connect to notification service: %v", err)
	} else {
		defer notifClient.Close()
		log.Printf("Подключено к Notification Service: %s", notificationAddr)
	}

	// ═══════════════════════════════════════════════════════════
	// gRPC #2: TASK API SERVER (для клиентов)
	// ═══════════════════════════════════════════════════════════
	go func() {
		lis, err := net.Listen("tcp", ":50052")
		if err != nil {
			log.Fatalf("Failed to listen on port 50052: %v", err)
		}

		grpcServer := grpc.NewServer()
		pbTask.RegisterTaskServiceServer(grpcServer, grpcServers.NewTaskGRPCServer(taskService))
		reflection.Register(grpcServer) // Включаем gRPC reflection для grpcurl

		fmt.Println("🚀 gRPC Task API запущен на порту 50052")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC Task API failed: %v", err)
		}
	}()

	// Handlers для REST API
	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)
	metricsHandler := handlers.NewMetricsHandler(metricsStorage)

	// Workers с gRPC клиентом для уведомлений
	taskWorker := workers.NewTaskWorker(taskService, notifClient, 3)
	taskWorker.StartBackground()

	// ═══════════════════════════════════════════════════════════
	// HTTP REST API
	// ═══════════════════════════════════════════════════════════
	http.HandleFunc("/register", authHandler.Register)
	http.HandleFunc("/login", authHandler.Login)
	http.Handle("/tasks/", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.HandleTasks)))
	http.HandleFunc("/search", searchtasks.Search) // Полнотекстовый поиск
	http.Handle("/metrics", metricsHandler.PrometheusHandler())
	http.HandleFunc("/metrics/json", metricsHandler.JSONHandler)

	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("Task Service запущен")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("REST API:        http://localhost:8080")
	fmt.Println("gRPC Task API:   localhost:50052 (для клиентов)")
	fmt.Println("gRPC Client:     → notification-service:50051")
	fmt.Println("Metrics:         http://localhost:8080/metrics")
	fmt.Println("Metrics JSON:    http://localhost:8080/metrics/json")
	fmt.Println("Workers:         3 активных воркера")
	fmt.Println("═══════════════════════════════════════════════════════")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
