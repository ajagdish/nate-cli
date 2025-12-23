package collector

import (
	"github.com/shirou/gopsutil/v3/net"
)

type NetworkInterfaceMetrics struct {
	Name        string
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64
}

func CollectNetworkMetrics() ([]NetworkInterfaceMetrics, error) {
	stats, err := net.IOCounters(true)
	if err != nil {
		return nil, err
	}

	var result []NetworkInterfaceMetrics
	for _, iface := range stats {
		result = append(result, NetworkInterfaceMetrics{
			Name:        iface.Name,
			BytesSent:   iface.BytesSent,
			BytesRecv:   iface.BytesRecv,
			PacketsSent: iface.PacketsSent,
			PacketsRecv: iface.PacketsRecv,
		})
	}

	return result, nil
}
