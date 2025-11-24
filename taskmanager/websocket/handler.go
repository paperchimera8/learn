package websocket

import (
	"log"
	"net/http"
)

func WsHandler(w http.ResponseWriter, r *http.Request) {

	// Получаем user_id из URL (?user_id=123)
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id required", http.StatusBadRequest)
		return
	}

	// Апгрейдим соединение
	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}

	// Сохраняем пользователя в память
	Clients[userID] = conn
	log.Println("User connected:", userID)

	// Читаем сообщения в цикле — так узнаём, когда клиент отключился
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("User disconnected:", userID)
			delete(Clients, userID)
			conn.Close()
			return
		}

		log.Printf("[%s] says: %s\n", userID, msg)
	}
}
