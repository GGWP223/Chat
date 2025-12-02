package main

import (
	"Chat/internal/app"

	log "github.com/sirupsen/logrus"
)

const (
	socketAddress = "localhost:8080"
)

func main() {
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: false,
		ForceColors:   true,
		DisableColors: false,
	})

	socket := app.NewServerApp(socketAddress)

	if err := socket.Start(); err != nil {
		log.Fatalf("Failed to start WebSocket: %v", err)
	}
}
