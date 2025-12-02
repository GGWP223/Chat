package socket

import (
	"Chat/internal/domain"
	"Chat/internal/transport"
	"encoding/json"
	"math/rand"
	"strconv"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

type Hub struct {
	Clients map[*domain.Client]any
	mu      sync.Mutex
	router  *transport.Router
}

func NewHub(router *transport.Router) *Hub {
	rand.Seed(time.Now().UnixNano())

	return &Hub{
		Clients: make(map[*domain.Client]any),
		router:  router,
	}
}

func (h *Hub) OnConnected(client *domain.Client) {
	h.mu.Lock()
	client.ID = strconv.Itoa(rand.Intn(900000) + 100000)
	h.Clients[client] = client
	h.mu.Unlock()

	h.SendMessage("id", client.ID, client)
	h.SendMessage("online", len(h.Clients))
}

func (h *Hub) OnDisconnected(client *domain.Client) {
	h.mu.Lock()
	delete(h.Clients, client)
	h.mu.Unlock()

	h.SendMessage("online", len(h.Clients))
}

func (h *Hub) OnMessage(client *domain.Client, message []byte) {
	if err := h.router.Handle(client, message); err != nil {
		log.Error("router handler error: ", err)
	}
}

func (h *Hub) OnSend(client *domain.Client, message []byte) {
	client.Send <- message
}

func (h *Hub) SendMessage(event string, payload any, clients ...*domain.Client) {
	msg := map[string]any{
		"type":    event,
		"payload": payload,
	}

	data, err := json.Marshal(msg)

	if err != nil {
		log.Error("json marshal error: ", err)
		return
	}

	log.Infof("send event (%v), to (%v), with payload (%v)", event, clients, payload)

	h.Broadcast(data, clients...)
}

func (h *Hub) Broadcast(data []byte, clients ...*domain.Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(clients) != 0 {
		for _, client := range clients {
			client.Send <- data
		}

		return
	}

	for client := range h.Clients {
		client.Send <- data
	}
}
