package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemMetrics holds the system stats we collect
type SystemMetrics struct {
	CPUPercent    float64
	MemoryPercent float64
	MemoryUsed    uint64
	MemoryTotal   uint64
	NetStats      []NetInterface
}

// NetInterface holds basic network stats for each interface
type NetInterface struct {
	Name        string
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64
}

// CollectSystemMetrics gathers CPU, memory, and network info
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
	netIOs, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("Network error: %w", err)
	}

	var interfaces []NetInterface
	for _, io := range netIOs {
		interfaces = append(interfaces, NetInterface{
			Name:        io.Name,
			BytesSent:   io.BytesSent,
			BytesRecv:   io.BytesRecv,
			PacketsSent: io.PacketsSent,
			PacketsRecv: io.PacketsRecv,
		})
	}

	return &SystemMetrics{
		CPUPercent:    cpuPercents[0],
		MemoryPercent: vm.UsedPercent,
		MemoryUsed:    vm.Used,
		MemoryTotal:   vm.Total,
		NetStats:      interfaces,
	}, nil
}
