package websocket

import (
    "log"

    "github.com/gorilla/websocket"
)

func SendToUser(userID string, message string) {
    con, ok := Clients[userID]
    if !ok {
        log.Println("User not connected:", userID)
        return
    }

    // Пытаемся отправить сообщение
    err := con.WriteMessage(websocket.TextMessage, []byte(message))
    if err != nil {
        log.Println("write error:", err)
        con.Close()
        delete(Clients, userID)
    }
}

