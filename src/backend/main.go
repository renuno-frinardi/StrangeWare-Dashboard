// Package main - entry point for StrangeWare Dashboard backend
package main

// Import packages for logger and other module
import (
	"log"
	"strangeware-dashboard/internal/config"
	"strangeware-dashboard/internal/server"
)

// Main entrypoint of the file
func main() {
	cfg := config.Load()
	srv := server.New(cfg)

	log.Printf("[Dashboard BE] StrangeWare API listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("[Dashboard BE] (ERROR) Server Stopped: %v", err)
	}
}
