package domain

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	ID         string `json:"id"`
	Connection *websocket.Conn
	Send       chan []byte
}
