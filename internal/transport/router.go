package transport

import (
	"Chat/internal/domain"
	"encoding/json"
	"fmt"
)

type Handler func(*domain.Client, json.RawMessage)

type Router struct {
	handlers map[string]Handler
	protocol *Protocol
}

func NewRouter(p *Protocol) *Router {
	return &Router{
		handlers: make(map[string]Handler),
		protocol: p,
	}
}

func (router *Router) Register(event string, h Handler) {
	router.handlers[event] = h
}

func (router *Router) Handle(c *domain.Client, raw []byte) error {
	event, payload, err := router.protocol.Decode(raw)
	
	if err != nil {
		return fmt.Errorf("error decoding message: %s", err)
	}

	handler, ok := router.handlers[event]

	if !ok {
		return fmt.Errorf("event '%s' not registered", event)
	}

	handler(c, payload)
	return nil
}
