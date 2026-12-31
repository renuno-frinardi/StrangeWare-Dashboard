// Collector Package - For fetching temp data
package collector

// Import packages for logger and other module
import (
	"context"
	"math"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"strangeware-dashboard/internal/config"

	"github.com/shirou/gopsutil/v4/sensors"
)

// Prefer package readings over individual cores. Ignore unrelated devices.
func cpuSensor(key string) (string, int) {
	switch {
	case strings.HasPrefix(key, "coretemp_package_id_"):
		return key, 1
	case key == "k10temp_tdie":
		return key, 2
	case key == "k10temp_tctl":
		return key, 3
	case key == "cpu-thermal", key == "cpu_thermal", key == "cpu_thermal_temp", key == "x86_pkg_temp":
		return key, 4
	case strings.HasPrefix(key, "coretemp_core_"):
		return "hottest_core", 5
	}
	return "", 0
}

// Restrict matching to identifiable components
func componentSensor(component, key string) (string, int) {
	switch component {
	case "cpu":
		return cpuSensor(key)
	case "memory":
		switch {
		case key == "spd5118", key == "jc42", strings.HasPrefix(key, "spd5118_"), strings.HasPrefix(key, "jc42_"):
			return key, 1
		}
	case "gpu":
		switch key {
		case "amdgpu_edge", "amdgpu", "nouveau", "nouveau_gpu", "i915_gpu", "xe_gpu", "gpu-thermal", "gpu_thermal":
			return key, 1
		case "nvidia-smi":
			return key, 2
		case "amdgpu_junction":
			return key, 3
		}
	case "motherboard":
		for _, label := range []string{"motherboard", "mainboard", "mb", "systin", "system", "board_temp", "motherboard_temp"} {
			if key == label || strings.HasSuffix(key, "_"+label) {
				return key, 1
			}
		}
	}
	return "", 0
}

// Select temperature
func selectTemperature(readings []sensors.TemperatureStat, component, sensor string) (sensors.TemperatureStat, bool) {
	var best sensors.TemperatureStat
	rank := 0
	for _, r := range readings {
		if math.IsNaN(r.Temperature) || math.IsInf(r.Temperature, 0) {
			continue
		}
		key, priority := componentSensor(component, strings.ToLower(r.SensorKey))
		if sensor == "hottest_core" {
			if key != sensor {
				continue
			}
		} else if sensor != "auto" {
			if r.SensorKey != sensor {
				continue
			}
			key, priority = sensor, 1
		}
		if priority == 0 || (rank != 0 && priority > rank) {
			continue
		}
		if priority == rank {
			if key > best.SensorKey || (key == best.SensorKey && r.Temperature <= best.Temperature) {
				continue
			}
		}
		rank, best = priority, r
		best.SensorKey = key
	}
	return best, rank != 0
}

// Treat missing tools, inaccessible GPUs and unsupported values as missing data.
func nvidiaReadings(ctx context.Context) []sensors.TemperatureStat {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=temperature.gpu", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return nil
	}
	var readings []sensors.TemperatureStat
	for _, line := range strings.Split(string(out), "\n") {
		if temp, err := strconv.ParseFloat(strings.TrimSpace(line), 64); err == nil {
			readings = append(readings, sensors.TemperatureStat{SensorKey: "nvidia-smi", Temperature: temp})
		}
	}
	return readings
}

// One sensor scan per interval feeds independent histories.
type TemperatureMonitor map[string]*TemperatureHistory

// Create new temp monitor
func NewTemperatureMonitor(cfg config.Temperature) TemperatureMonitor {
	histories := make(TemperatureMonitor)
	for component, sensor := range map[string]string{
		"cpu": cfg.Sensor, "memory": cfg.MemorySensor, "gpu": cfg.GPUSensor, "motherboard": cfg.BoardSensor,
	} {
		settings := cfg
		if sensor == "" {
			sensor = "auto"
		}
		settings.Sensor = sensor
		if component != "cpu" && cfg.StateFile != "" {
			ext := filepath.Ext(cfg.StateFile)
			settings.StateFile = strings.TrimSuffix(cfg.StateFile, ext) + "-" + component + ext
		}
		histories[component] = newTemperatureHistory(settings, component)
	}
	return histories
}

// Sample temperatur emonitor
func (m TemperatureMonitor) sample(ctx context.Context) {
	readings, _ := sensors.TemperaturesWithContext(ctx)
	gpu := m["gpu"].sensorForScan(time.Now())
	if gpu == "auto" || gpu == "nvidia-smi" {
		if _, ok := selectTemperature(readings, "gpu", gpu); !ok {
			readings = append(readings, nvidiaReadings(ctx)...)
		}
	}
	if ctx.Err() != nil {
		return
	}
	now := time.Now().UTC()
	for component, h := range m {
		r, ok := selectTemperature(readings, component, h.sensorForScan(now))
		h.record(now, r, ok)
	}
}

// Save temperature monitor
func (m TemperatureMonitor) save() {
	for _, h := range m {
		h.save()
	}
}

// Main run function
func (m TemperatureMonitor) Run(ctx context.Context) {
	cfg := m["cpu"].cfg
	sample := time.NewTicker(cfg.Interval)
	save := time.NewTicker(cfg.SaveInterval)
	defer sample.Stop()
	defer save.Stop()
	defer m.save()
	m.sample(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-save.C:
			m.save()
		case <-sample.C:
			m.sample(ctx)
		}
	}
}
