// Package main starts the StrangeWare Dashboard API.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"strangeware-dashboard/internal/config"
	"strangeware-dashboard/internal/server"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	srv, stop := server.New(config.Load())
	log.Printf("[Dashboard BE] StrangeWare API listening on %s", srv.Addr)
	result := make(chan error, 1)
	go func() { result <- srv.ListenAndServe() }()
	select {
	case err := <-result:
		stop()
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		timeout, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if err := srv.Shutdown(timeout); err != nil {
			log.Printf("Shutdown: %v", err)
		}
		stop()
	}
}
