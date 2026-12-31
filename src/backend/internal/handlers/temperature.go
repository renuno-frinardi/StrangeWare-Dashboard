// Package handlers - HTTP handler for temp endpoint
package handlers

// Import packages for logger and other module
import (
	"net/http"
	"time"

	"strangeware-dashboard/internal/collector"
)

// Temperature response
type temperatureResponse struct {
	collector.TemperatureWindow
	Component string              `json:"component"`
	Readings  map[string]*float64 `json:"readings"`
}

// Temperature history handler
func TemperatureHistory(monitor collector.TemperatureMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		component := query.Get("component")
		if component == "" {
			component = "cpu"
		}
		history, ok := monitor[component]
		if !ok {
			writeJSONError(w, http.StatusBadRequest, "component must be cpu, memory, gpu or motherboard")
			return
		}
		label := query.Get("range")
		if label == "" {
			label = "1h"
		}
		span := map[string]time.Duration{"1h": time.Hour, "5h": 5 * time.Hour, "7h": 7 * time.Hour}[label]
		if span == 0 {
			writeJSONError(w, http.StatusBadRequest, "range must be 1h, 5h or 7h")
			return
		}
		var since time.Time
		if raw := query.Get("since"); raw != "" {
			var err error
			since, err = time.Parse(time.RFC3339Nano, raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "since must be an RFC3339 timestamp")
				return
			}
		}
		window := history.Window(span, since)
		window.Range = label
		readings := make(map[string]*float64, len(monitor))
		for key, h := range monitor {
			readings[key] = h.Current()
		}
		readings[component] = window.Current
		writeJSON(w, http.StatusOK, temperatureResponse{window, component, readings})
	}
}
