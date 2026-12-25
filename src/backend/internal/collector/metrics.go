// Collector Package - For fetching server data
package collector

// Import packages for logger and other module
import (
	"context"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	psnet "github.com/shirou/gopsutil/v4/net"
)

// CPUStats
type CPUStats struct {
	Percent float64   `json:"percent"`
	Cores   int       `json:"cores"`
	PerCore []float64 `json:"per_core"`
}

// LoadAvg
type LoadAvg struct {
	Avg1  float64 `json:"avg1"`
	Avg5  float64 `json:"avg5"`
	Avg15 float64 `json:"avg15"`
}

// MemoryStats
type MemoryStats struct {
	Total   uint64  `json:"total"` // bytes
	Used    uint64  `json:"used"`  // bytes
	Percent float64 `json:"percent"`
}

// DiskStats
type DiskStats struct {
	Mount   string  `json:"mount"`
	Device  string  `json:"device"`
	FsType  string  `json:"fstype"`
	Total   uint64  `json:"total"` // bytes
	Used    uint64  `json:"used"`  // bytes
	Percent float64 `json:"percent"`
}

// NetworkStats
type NetworkStats struct {
	BytesSentPerSec float64 `json:"bytes_sent_per_sec"`
	BytesRecvPerSec float64 `json:"bytes_recv_per_sec"`
	TotalSent       uint64  `json:"total_sent"` // bytes sent today
	TotalRecv       uint64  `json:"total_recv"` // bytes received today
}

// HostInfo
type HostInfo struct {
	Hostname  string   `json:"hostname"`
	OS        string   `json:"os"`
	Platform  string   `json:"platform"`
	Version   string   `json:"version"`
	UptimeSec uint64   `json:"uptime_sec"`
	IPs       []string `json:"ips"`
}

// Snapshot for each info to frontend
type Snapshot struct {
	Timestamp time.Time    `json:"timestamp"`
	CPU       CPUStats     `json:"cpu"`
	Load      LoadAvg      `json:"load"`
	Memory    MemoryStats  `json:"memory"`
	Disks     []DiskStats  `json:"disks"`
	Network   NetworkStats `json:"network"`
	Host      HostInfo     `json:"host"`
}

// Collectur data type for system structure
type Collector struct {
	mu sync.Mutex

	netMu         sync.Mutex
	netState      networkState
	netStateFile  string
	netBootTime   uint64
	netSaveFailed bool
}

// Construct new collector
func New(ctx context.Context, networkStateFile string) *Collector {
	state, err := loadNetworkState(networkStateFile)
	if err != nil {
		log.Printf("[Dashboard BE] Cannot load daily network totals: %v", err)
	}
	bootTime, _ := host.BootTime()
	c := &Collector{netState: state, netStateFile: networkStateFile, netBootTime: bootTime}
	next := nextLocalMidnight(time.Now())
	c.collectNetwork()
	go c.sampleNetworkAtMidnight(ctx, next)
	return c
}

// Duration for sampling CPU percent per req
const cpuSampleDuration = 300 * time.Millisecond

// Collector for snapshot
func (c *Collector) Collect() (Snapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	snap := Snapshot{Timestamp: time.Now()}

	// CPU
	if total, err := cpu.Percent(cpuSampleDuration, false); err == nil && len(total) > 0 {
		snap.CPU.Percent = total[0]
	}
	if perCore, err := cpu.Percent(0, true); err == nil {
		snap.CPU.PerCore = perCore
	}
	if cores, err := cpu.Counts(true); err == nil {
		snap.CPU.Cores = cores
	}

	// Load average
	if avg, err := load.Avg(); err == nil && avg != nil {
		snap.Load = LoadAvg{Avg1: avg.Load1, Avg5: avg.Load5, Avg15: avg.Load15}
	}

	// Memory
	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		snap.Memory = MemoryStats{Total: vm.Total, Used: vm.Used, Percent: vm.UsedPercent}
	}

	// Disk
	snap.Disks = collectDisks()

	// Network
	snap.Network = c.collectNetwork()

	// Host
	snap.Host = collectHost()

	return snap, nil
}

// collectDisks data
func collectDisks() []DiskStats {
	pseudo := map[string]bool{
		"tmpfs": true, "devtmpfs": true, "devfs": true, "overlay": true,
		"proc": true, "sysfs": true, "cgroup": true, "cgroup2": true,
		"squashfs": true, "efivarfs": true, "fusectl": true, "mqueue": true,
		"hugetlbfs": true, "debugfs": true, "tracefs": true, "configfs": true,
		"fuse.lxcfs": true, "nsfs": true, "bpf": true, "autofs": true,
	}

	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil
	}

	var out []DiskStats
	seen := map[string]bool{}
	hostRoot := os.Getenv("HOST_ROOT")
	for _, p := range partitions {
		if pseudo[p.Fstype] || seen[p.Mountpoint] {
			continue
		}
		usage, err := disk.Usage(filepath.Join(hostRoot, p.Mountpoint))
		if err != nil || usage.Total == 0 {
			continue
		}
		seen[p.Mountpoint] = true
		out = append(out, DiskStats{
			Mount:   p.Mountpoint,
			Device:  p.Device,
			FsType:  p.Fstype,
			Total:   usage.Total,
			Used:    usage.Used,
			Percent: usage.UsedPercent,
		})
	}
	return out
}

func nextLocalMidnight(now time.Time) time.Time {
	year, month, day := now.Date()
	return time.Date(year, month, day+1, 0, 0, 0, 0, now.Location())
}

// Take a baseline at midnight even when the dashboard is closed.
func (c *Collector) sampleNetworkAtMidnight(ctx context.Context, next time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
			c.collectNetwork()
			next = nextLocalMidnight(time.Now())
		}
	}
}

func (c *Collector) collectNetwork() NetworkStats {
	c.netMu.Lock()
	defer c.netMu.Unlock()

	counters, err := psnet.IOCounters(false)
	now := time.Now()
	if err != nil || len(counters) == 0 {
		if sameDay(c.netState.SampleTime.In(now.Location()), now) {
			return NetworkStats{TotalSent: c.netState.TotalSent, TotalRecv: c.netState.TotalRecv}
		}
		return NetworkStats{}
	}
	stats := c.recordNetworkSample(now, counters[0].BytesSent, counters[0].BytesRecv)
	if err := saveNetworkState(c.netStateFile, c.netState); err != nil {
		if !c.netSaveFailed {
			log.Printf("[Dashboard BE] Cannot save daily network totals: %v", err)
		}
		c.netSaveFailed = true
	} else {
		c.netSaveFailed = false
	}
	return stats
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

func (c *Collector) recordNetworkSample(now time.Time, sent, recv uint64) NetworkStats {
	var stats NetworkStats
	previous := c.netState
	rebooted := previous.BootTime != 0 && c.netBootTime != 0 && previous.BootTime != c.netBootTime
	// Clamp negative deltas to zero if the system counters reset.
	sentDelta := sent - min(sent, previous.Sent)
	recvDelta := recv - min(recv, previous.Recv)
	if elapsed := now.Sub(previous.SampleTime).Seconds(); !rebooted && !previous.SampleTime.IsZero() && elapsed > 0 {
		stats.BytesSentPerSec = float64(sentDelta) / elapsed
		stats.BytesRecvPerSec = float64(recvDelta) / elapsed
	}

	if !previous.SampleTime.IsZero() && sameDay(previous.SampleTime.In(now.Location()), now) {
		stats.TotalSent = previous.TotalSent
		stats.TotalRecv = previous.TotalRecv
		if !rebooted {
			stats.TotalSent += sentDelta
			stats.TotalRecv += recvDelta
		}
	}
	if rebooted && sameDay(time.Unix(int64(c.netBootTime), 0).In(now.Location()), now) {
		stats.TotalSent += sent
		stats.TotalRecv += recv
	}
	c.netState = networkState{
		SampleTime: now, BootTime: c.netBootTime, Sent: sent, Recv: recv,
		TotalSent: stats.TotalSent, TotalRecv: stats.TotalRecv,
	}
	return stats
}

// collectHost reading host info and IP
func collectHost() HostInfo {
	info := HostInfo{IPs: []string{}}

	if hi, err := host.Info(); err == nil {
		info.Hostname = hi.Hostname
		info.OS = hi.OS
		info.Platform = hi.Platform
		info.Version = hi.PlatformVersion
		info.UptimeSec = hi.Uptime
	}

	for _, name := range []string{"tailscale0", "eth0"} {
		iface, err := net.InterfaceByName(name)
		if err != nil || iface.Flags&net.FlagUp == 0 {
			continue
		}
		if name == "eth0" && iface.Flags&net.FlagRunning == 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ip := ipnet.IP.To4(); ip != nil {
					info.IPs = append(info.IPs, ip.String())
				}
			}
		}
	}

	return info
}
