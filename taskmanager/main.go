package main

import (
	"fmt"
	"net/http"
	"taskmanager/handlers"
	"taskmanager/middleware"
	"taskmanager/pkg/db"
	"taskmanager/repositories"
	"taskmanager/services"
	"taskmanager/websocket"
	"taskmanager/workers"
)

func main() {
	db.ConnectDB()

	// DI: Создаем repositories
	userRepo := repositories.NewUserRepository(db.DB)
	taskRepo := repositories.NewTaskRepository(db.DB)

	// DI: Создаем services
	authService := services.NewAuthService(userRepo)
	taskService := services.NewTaskService(taskRepo)

	// DI: Создаем handlers
	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)

	// DI: Создаем и запускаем workers
	taskWorker := workers.NewTaskWorker(taskService, 3)
	taskWorker.StartBackground()

	// Запускаем обработчик WebSocket уведомлений
	go websocket.StartNotify()

	// Регистрация маршрутов
	http.HandleFunc("/register", authHandler.Register)
	http.HandleFunc("/login", authHandler.Login)
	http.Handle("/tasks/", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.HandleTasks)))

	// WebSocket endpoint
	http.HandleFunc("/ws", websocket.WsHandler)

	fmt.Println("Сервер запущен на порту 8080")
	fmt.Println("Воркеры запущены (3 воркера)")
	fmt.Println("WebSocket доступен на ws://localhost:8080/ws")
	http.ListenAndServe(":8080", nil)
}
