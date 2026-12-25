// Package handlers - HTTP handler for metrics endpoint
package handlers

// Import packages for logger and other module
import (
	"encoding/json"
	"log"
	"net/http"

	"strangeware-dashboard/internal/collector"
)

// MetricsHandler for GET /api/v1/metrics
type MetricsHandler struct {
	collector *collector.Collector
}

// New metrics handler creator
func NewMetricsHandler(c *collector.Collector) *MetricsHandler {
	return &MetricsHandler{collector: c}
}

// Serve HTTP for request
func (h *MetricsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	snap, err := h.collector.Collect()
	if err != nil {
		log.Printf("[Metrics] Failed fetching metric: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "Failed fetching metrics for server")
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

// Sending JSON response
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("[http] gagal menulis respons JSON: %v", err)
	}
}

// Sending JSON error response
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
