package server

import (
	"errors"
	"log"
	"net"
	"net/http"
	"time"
)

func StartProfilingServer(address string) (*http.Server, error) {

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}

	pprofServer := &http.Server{
		Addr:              address,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("pprof started at http://%s/debug/pprof/", listener.Addr())

		if err := pprofServer.Serve(listener); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Printf("pprof server: %v", err)
		}
	}()

	return pprofServer, nil
}
