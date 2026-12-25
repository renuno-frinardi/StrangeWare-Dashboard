// Package config loads the backend configuration from environment variables.
package config

import "os"

// Config contains the API server settings.
type Config struct {
	Host             string
	Port             string
	NetworkStateFile string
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
		Host:             getenv("SW_API_HOST", "127.0.0.1"),
		Port:             getenv("SW_PORT", "8080"),
		NetworkStateFile: getenv("SW_NETWORK_STATE_FILE", ".strangeware/network-state.json"),
	}
}
