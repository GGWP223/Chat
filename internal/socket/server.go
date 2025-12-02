package socket

import (
	"Chat/internal/domain"
	"net/http"

	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
)

type Server struct {
	upgrader       *websocket.Upgrader
	onConnected    func(client *domain.Client)
	onDisconnected func(client *domain.Client)
	onMessage      func(client *domain.Client, message []byte)
}

func NewServer() *Server {
	return &Server{
		upgrader: &websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (server *Server) OnConnected(f func(client *domain.Client)) {
	server.onConnected = f
}

func (server *Server) OnDisconnected(f func(client *domain.Client)) {
	server.onDisconnected = f
}

func (server *Server) OnMessage(f func(client *domain.Client, message []byte)) {
	server.onMessage = f
}

func (server *Server) Upgrade(w http.ResponseWriter, r *http.Request) {
	conn, err := server.upgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Errorf("upgrader error: %v", err)
	}

	client := &domain.Client{
		Connection: conn,
		Send:       make(chan []byte, 256),
	}

	if server.onConnected != nil {
		server.onConnected(client)
	}

	go server.read(client)
	go server.write(client)

	log.Infof("Upgrade WebSocket connection from %s", conn.RemoteAddr().String())
}

func (server *Server) read(client *domain.Client) {
	defer func() {
		if server.onDisconnected != nil {
			server.onDisconnected(client)
		}

		if err := client.Connection.Close(); err != nil {
			log.Errorf("error closing client: %v", err)
		}
	}()

	for {
		_, message, err := client.Connection.ReadMessage()

		if err != nil {
			log.Errorf("failed to read message: %v", err)
			break
		}

		if server.onMessage != nil {
			server.onMessage(client, message)
		}
	}
}

func (server *Server) write(client *domain.Client) {
	for msg := range client.Send {
		if err := client.Connection.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Errorf("Failed to write message: %v", err)
			break
		}
	}
}
