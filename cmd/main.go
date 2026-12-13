package main

import (
	"akva/internal/network/server"
	"akva/internal/network/storage"
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {

	address := os.Getenv("AKVA_ADDRESS")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	storage := storage.New()
	server, err := server.New(storage)
	if err != nil {
		log.Printf("server error: %v\n", err)
	}

	if err := server.StartListening(ctx, address); err != nil {
		if errors.Is(err, context.Canceled) {
			log.Print("received stop signal\n")
		} else {
			log.Printf("start listening error: %s\n", err)
		}
	}
}
