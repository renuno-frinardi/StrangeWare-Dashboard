// Package colelctor - Collector for metrics and stuffs
package collector

// Import packages for logger and other module
import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Network state for network metric recap
type networkState struct {
	SampleTime time.Time `json:"sample_time"`
	BootTime   uint64    `json:"boot_time"`
	Sent       uint64    `json:"sent"`
	Recv       uint64    `json:"recv"`
	TotalSent  uint64    `json:"total_sent"`
	TotalRecv  uint64    `json:"total_recv"`
}

// Loading network recap
func loadNetworkState(path string) (networkState, error) {
	if path == "" {
		return networkState{}, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return networkState{}, nil
	}
	if err != nil {
		return networkState{}, err
	}
	var state networkState
	if err := json.Unmarshal(data, &state); err != nil {
		return networkState{}, fmt.Errorf("decode %q: %w", path, err)
	}
	if state.SampleTime.IsZero() {
		return networkState{}, fmt.Errorf("missing sample time in %q", path)
	}
	return state, nil
}

// Saving network recap
func saveNetworkState(path string, state networkState) error {
	return saveJSON(path, state)
}

func saveJSON(path string, state any) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := json.NewEncoder(tmp).Encode(state); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
