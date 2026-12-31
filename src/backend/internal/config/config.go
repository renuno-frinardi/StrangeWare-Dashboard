// Package config loads the backend configuration from environment variables.
package config

// Import packages for logger and other module
import (
	"log"
	"os"
	"time"
)

// Temperature struct
type Temperature struct {
	Interval, Retention, SaveInterval    time.Duration
	StateFile, Sensor                    string
	MemorySensor, GPUSensor, BoardSensor string
}

// Duration for temp
func duration(key string, fallback, minimum, maximum time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < minimum || d > maximum || d%time.Second != 0 {
		log.Printf("Invalid %s, using %s", key, fallback)
		return fallback
	}
	return d
}

// Config contains the API server settings.
type Config struct {
	Host             string
	Port             string
	NetworkStateFile string
	Temperature      Temperature
}

// Fetching env
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load env configuration with fallback
func Load() Config {
	return Config{
		Temperature: Temperature{
			Interval:     duration("SW_TEMPERATURE_INTERVAL", 10*time.Second, time.Second, time.Minute),
			Retention:    duration("SW_TEMPERATURE_RETENTION", 7*time.Hour, 7*time.Hour, 24*time.Hour),
			SaveInterval: duration("SW_TEMPERATURE_SAVE_INTERVAL", time.Minute, time.Second, time.Hour),
			StateFile:    getenv("SW_TEMPERATURE_STATE_FILE", ".strangeware/temperature-history.json"),
			Sensor:       getenv("SW_TEMPERATURE_SENSOR", "auto"),
			MemorySensor: getenv("SW_TEMPERATURE_MEMORY_SENSOR", "auto"),
			GPUSensor:    getenv("SW_TEMPERATURE_GPU_SENSOR", "auto"),
			BoardSensor:  getenv("SW_TEMPERATURE_MOTHERBOARD_SENSOR", "auto"),
		},
		Host:             getenv("SW_API_HOST", "127.0.0.1"),
		Port:             getenv("SW_PORT", "8080"),
		NetworkStateFile: getenv("SW_NETWORK_STATE_FILE", ".strangeware/network-state.json"),
	}
}
