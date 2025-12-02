package socket

import (
	"Chat/internal/domain"
	"Chat/internal/transport"
	"encoding/json"
	"time"

	log "github.com/sirupsen/logrus"
)

type Registrar struct {
	Router   *transport.Router
	Protocol *transport.Protocol
	Hub      *Hub
}

func NewRegistrar(Router *transport.Router, Protocol *transport.Protocol, Hub *Hub) *Registrar {
	return &Registrar{
		Router:   Router,
		Protocol: Protocol,
		Hub:      Hub,
	}
}

func (registrar *Registrar) RegisterMessage() {
	registrar.Router.Register("message", func(client *domain.Client, message json.RawMessage) {
		msg := domain.Message{}

		if err := json.Unmarshal(message, &msg); err != nil {
			log.Error("payload protocol decode error: ", err)
		}

		msg.Time = time.Now().Format("2006-01-02 15:04:05")
		msg.FromID = client.ID

		data, err := registrar.Protocol.Encode("message", msg)

		if err != nil {
			log.Error("message protocol encode error: ", err)
			return
		}

		log.Infof("send message: %s", data)

		var clients []*domain.Client

		if msg.ToID != "" {
			clients = append(clients, client)

			for c, _ := range registrar.Hub.Clients {
				if c.ID == msg.ToID {
					clients = append(clients, c)
					break
				}
			}
		}

		registrar.Hub.Broadcast(data, clients...)
	})
}
