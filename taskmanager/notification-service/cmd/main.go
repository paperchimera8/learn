package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	grpcserver "notification-service/internal/grpc"
	"notification-service/internal/websocket"
	pb "notification-service/pb"

	"google.golang.org/grpc"
)

func main() {
	// ═══════════════════════════════════════════════════════════
	// gRPC SERVER (принимает уведомления от Task Service)
	// ═══════════════════════════════════════════════════════════
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Failed to listen on port 50051: %v", err)
		}

		grpcServer := grpc.NewServer()
		pb.RegisterNotificationServiceServer(grpcServer, grpcserver.NewNotificationServer())

		fmt.Println("🚀 gRPC Notification Server запущен на порту 50051")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	// ═══════════════════════════════════════════════════════════
	// WEBSOCKET SERVER (для браузеров)
	// ═══════════════════════════════════════════════════════════
	http.HandleFunc("/ws", websocket.WsHandler)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("🚀 Notification Service запущен")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("📡 gRPC Server:     localhost:50051 (принимает от Task Service)")
	fmt.Println("🌐 WebSocket:       ws://localhost:8081/ws?user_id=X")
	fmt.Println("💚 Health:          http://localhost:8081/health")
	fmt.Println("═══════════════════════════════════════════════════════")

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
