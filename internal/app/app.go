package app

import (
	"Chat/internal/domain"
	"Chat/internal/socket"
	"Chat/internal/transport"
	"context"
	"net/http"
	"time"
)

type app struct {
	mux *http.ServeMux
	srv *http.Server
}

func NewServerApp(address string) domain.App {
	mux := http.NewServeMux()

	return &app{
		mux: mux,
		srv: &http.Server{
			Addr:    address,
			Handler: mux,
		},
	}
}

func (s *app) Start() error {
	srv := socket.NewServer()
	protocol := transport.NewProtocol()
	router := transport.NewRouter(protocol)
	hub := socket.NewHub(router)
	registrar := socket.NewRegistrar(router, protocol, hub)

	registrar.RegisterMessage()

	srv.OnConnected(hub.OnConnected)
	srv.OnDisconnected(hub.OnDisconnected)
	srv.OnMessage(hub.OnMessage)

	s.mux.HandleFunc("/upg", srv.Upgrade)

	return s.srv.ListenAndServe()
}

func (s *app) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)

	defer cancel()

	return s.srv.Shutdown(ctx)
}
