// Package server menyediakan router API dan middleware HTTP.
package server

// Import packages for logger and other module
import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"strangeware-dashboard/internal/collector"
	"strangeware-dashboard/internal/config"
	"strangeware-dashboard/internal/handlers"
)

// Create http server for all route
func New(cfg config.Config) (*http.Server, func()) {
	ctx, stopCollector := context.WithCancel(context.Background())
	c := collector.New(ctx, cfg.NetworkStateFile)

	temperatures := collector.NewTemperatureMonitor(cfg.Temperature)
	done := make(chan struct{})
	go func() {
		defer close(done)
		temperatures.Run(ctx)
	}()

	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/temperature/history", handlers.TemperatureHistory(temperatures))

	// Backend API route definition
	mux.Handle("GET /api/v1/metrics", handlers.NewMetricsHandler(c))

	srv := &http.Server{
		Addr:         net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:      withMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	return srv, func() {
		stopCollector()
		<-done
	}
}

// Add logging and panic recovery to each API endpoint
func withMiddleware(next http.Handler) http.Handler {
	return recoverMW(logMW(next))
}

// Logger for each request
func logMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rw, r)

		log.Printf("[Dashboard BE] %s %s -> %d (%s)", r.Method, r.URL.Path, rw.status, time.Since(start).Round(time.Microsecond))
	})
}

// Error recovery for each request
func recoverMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[Dashboard FE] (ERROR) %s %s: %v", r.Method, r.URL.Path, err)
				http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusRecorder for logging
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// Write header and for response
func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}
