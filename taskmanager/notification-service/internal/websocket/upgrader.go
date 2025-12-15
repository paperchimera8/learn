package websocket

import (
    "net/http"

    "github.com/gorilla/websocket"
)

var Clients = make(map[string]*websocket.Conn)

var Upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}