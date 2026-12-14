package main

import (
	"akva/internal/network/server"
	"akva/internal/storage"
	"context"
	"errors"
	"log"
	_ "net/http/pprof" // #nosec G108 -- pprof available only on development environment
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

func main() {

	address := os.Getenv("AKVA_ADDRESS")
	profilingAddress := os.Getenv("AKVA_PROFILER_ADDRES")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pprofServer, err := server.StartProfilingServer(profilingAddress)
	if err != nil {
		log.Printf("start profiling server error: %v\n", err)
	} else {
		defer func() {
			_ = pprofServer.Close()
		}()
	}

	storage := storage.New()
	server, err := server.New(storage)
	if err != nil {
		log.Printf("server error: %v\n", err)
	}

	log.Printf("starting server %s", strconv.Quote(address))

	if err := server.StartListening(ctx, address); err != nil {
		if errors.Is(err, context.Canceled) {
			log.Print("received stop signal\n")
		} else {
			log.Printf("start listening error: %v\n", err)
		}
	}
}
