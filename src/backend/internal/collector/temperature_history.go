// Collector Package - For fetching temperature history
package collector

// Import packages for logger and other module
import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"strangeware-dashboard/internal/config"

	"github.com/shirou/gopsutil/v4/sensors"
)

// Temperature sample struct
type TemperatureSample struct {
	Timestamp   time.Time `json:"timestamp"`
	Temperature float64   `json:"temperature"`
}

// Temperature struct
type temperatureState struct {
	Sensor  string              `json:"sensor"`
	Samples []TemperatureSample `json:"samples"`
}

// Temperature summary
type TemperatureSummary struct {
	Min float64 `json:"min"`
	Avg float64 `json:"avg"`
	Max float64 `json:"max"`
}

// Temperature window
type TemperatureWindow struct {
	temperatureState
	Range       string              `json:"range"`
	Unit        string              `json:"unit"`
	End         time.Time           `json:"end"`
	IntervalSec int                 `json:"interval_sec"`
	Available   bool                `json:"available"`
	Current     *float64            `json:"current"`
	Summary     *TemperatureSummary `json:"summary"`
	High        float64             `json:"high,omitempty"`
	Critical    float64             `json:"critical,omitempty"`
	Delta       bool                `json:"delta"`
	Count       int                 `json:"count"`
}

// Temperature struct
type TemperatureHistory struct {
	cfg            config.Temperature
	mu             sync.RWMutex
	sensor         string
	available      bool
	high, critical float64
	ring           []TemperatureSample
	next, count    int
}

// Create temp history
func newTemperatureHistory(cfg config.Temperature, component string) *TemperatureHistory {
	h := &TemperatureHistory{cfg: cfg, ring: make([]TemperatureSample, cfg.Retention/cfg.Interval)}
	if cfg.StateFile == "" {
		return h
	}
	data, err := os.ReadFile(cfg.StateFile)
	if errors.Is(err, os.ErrNotExist) {
		return h
	}
	var state temperatureState
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil {
		log.Printf("Cannot load temperature history: %v", err)
		return h
	}
	_, priority := componentSensor(component, state.Sensor)
	if cfg.Sensor == "auto" && priority == 0 && !(component == "cpu" && state.Sensor == "hottest_core") {
		return h
	}
	if cfg.Sensor != "auto" && cfg.Sensor != state.Sensor {
		return h
	}
	h.sensor = state.Sensor
	now := time.Now()
	cutoff := now.Add(-cfg.Retention)
	for _, s := range state.Samples {
		if s.Timestamp.After(cutoff) && !s.Timestamp.After(now) {
			h.append(s)
		}
	}
	return h
}

// Get latest temp
func (h *TemperatureHistory) latest() TemperatureSample {
	return h.ring[(h.next+len(h.ring)-1)%len(h.ring)]
}

// Leaving gap if read failure
func (h *TemperatureHistory) sensorForScan(now time.Time) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.count > 0 && h.latest().Timestamp.After(now.Add(-h.cfg.Retention)) {
		return h.sensor
	}
	return h.cfg.Sensor
}

// Append temperature
func (h *TemperatureHistory) append(s TemperatureSample) {
	if h.count > 0 && !s.Timestamp.After(h.latest().Timestamp) {
		return
	}
	h.ring[h.next] = s
	h.next = (h.next + 1) % len(h.ring)
	h.count = min(h.count+1, len(h.ring))
}

// Record temperature
func (h *TemperatureHistory) record(now time.Time, r sensors.TemperatureStat, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.available = ok
	if !ok {
		return
	}
	if r.SensorKey != h.sensor {
		h.sensor = r.SensorKey
		h.next, h.count = 0, 0
	}
	h.high, h.critical = r.High, r.Critical
	h.append(TemperatureSample{now, r.Temperature})
}

// Copy the requested window in chronological order before encoding or writing.
func (h *TemperatureHistory) snapshot(span time.Duration) TemperatureWindow {
	h.mu.RLock()
	defer h.mu.RUnlock()
	now := time.Now().UTC()
	w := TemperatureWindow{End: now, Unit: "celsius", IntervalSec: int(h.cfg.Interval / time.Second), High: h.high, Critical: h.critical}
	w.Sensor = h.sensor
	w.Samples = make([]TemperatureSample, 0, min(h.count, int(span/h.cfg.Interval)+1))
	cutoff := now.Add(-span)
	for i := h.count; i > 0; i-- {
		s := h.ring[(h.next+len(h.ring)-i)%len(h.ring)]
		if s.Timestamp.After(cutoff) && !s.Timestamp.After(now) {
			w.Samples = append(w.Samples, s)
		}
	}
	w.Count = len(w.Samples)
	if w.Count > 0 {
		latest := &w.Samples[w.Count-1]
		if h.available && now.Sub(latest.Timestamp) < 2*h.cfg.Interval {
			w.Available = true
			w.Current = &latest.Temperature
		}
	}
	return w
}

// Set temperature window span
func (h *TemperatureHistory) Window(span time.Duration, since time.Time) TemperatureWindow {
	w := h.snapshot(span)
	if w.Count == 0 {
		return w
	}
	summary := TemperatureSummary{Min: w.Samples[0].Temperature, Max: w.Samples[0].Temperature}
	start := 0
	for i, s := range w.Samples {
		summary.Min = min(summary.Min, s.Temperature)
		summary.Max = max(summary.Max, s.Temperature)
		summary.Avg += s.Temperature
		if s.Timestamp.Equal(since) {
			start = i + 1
		}
	}
	summary.Avg /= float64(w.Count)
	w.Summary = &summary
	w.Delta = start > 0
	w.Samples = w.Samples[start:]
	return w
}

// Current returns a copy without allocating the entire history for each tab.
func (h *TemperatureHistory) Current() *float64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if !h.available || h.count == 0 {
		return nil
	}
	latest := h.latest()
	if time.Since(latest.Timestamp) >= 2*h.cfg.Interval {
		return nil
	}
	return &latest.Temperature
}

// Save temperature to JSON
func (h *TemperatureHistory) save() {
	if err := saveJSON(h.cfg.StateFile, h.snapshot(h.cfg.Retention).temperatureState); err != nil {
		log.Printf("Cannot save temperature history: %v", err)
	}
}
