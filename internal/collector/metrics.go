package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemMetrics holds CPU, memory, and network info
type SystemMetrics struct {
	CPUPercent    float64
	MemoryUsed    uint64
	MemoryTotal   uint64
	MemoryPercent float64
	Network       map[string]*NetMetrics
}

type NetMetrics struct {
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64

	// For rate calculation
	PrevBytesSent uint64
	PrevBytesRecv uint64

	BytesSentRate    float64
	BytesRecvRate    float64
	BandwidthPercent float64
}

// CollectSystemMetrics gathers CPU, memory, and network metrics
func CollectSystemMetrics() (*SystemMetrics, error) {
	// CPU
	cpuPercents, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("CPU error: %w", err)
	}

	// Memory
	vm, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("Memory error: %w", err)
	}

	// Network
	netStats, err := net.IOCounters(true) // per interface
	if err != nil {
		return nil, fmt.Errorf("Network error: %w", err)
	}

	network := make(map[string]*NetMetrics)
	for _, s := range netStats {
		network[s.Name] = &NetMetrics{
			BytesSent:   s.BytesSent,
			BytesRecv:   s.BytesRecv,
			PacketsSent: s.PacketsSent,
			PacketsRecv: s.PacketsRecv,
		}
	}

	return &SystemMetrics{
		CPUPercent:    cpuPercents[0],
		MemoryUsed:    vm.Used,
		MemoryTotal:   vm.Total,
		MemoryPercent: vm.UsedPercent,
		Network:       network,
	}, nil
}

// Helper: convert bytes to human-readable
func FormatBytes(bytes uint64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func (n *NetMetrics) SendRate() float64 {
	return float64(n.BytesSent-n.PrevBytesSent) / 1024 / 1024 // MB/s
}

func (n *NetMetrics) RecvRate() float64 {
	return float64(n.BytesRecv-n.PrevBytesRecv) / 1024 / 1024 // MB/s
}

// Optional: update prev counters after each tick
func (n *NetMetrics) UpdatePrev() {
	n.PrevBytesSent = n.BytesSent
	n.PrevBytesRecv = n.BytesRecv
}
