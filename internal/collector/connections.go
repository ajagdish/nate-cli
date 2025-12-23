package collector

import (
	"fmt"
	"sort"

	"github.com/shirou/gopsutil/v3/net"
)

// ConnMetrics represents a network connection for display purposes
type ConnMetrics struct {
	Laddr  string
	Raddr  string
	Status string
}

// TopConnections returns the N most frequent remote addresses currently connected
func TopConnections(n int) ([]ConnMetrics, error) {
	conns, err := net.Connections("tcp")
	if err != nil {
		return nil, fmt.Errorf("error fetching connections: %w", err)
	}

	connMap := make(map[string]int)
	connDetails := make(map[string]string)

	for _, c := range conns {
		key := fmt.Sprintf("%s:%d -> %s:%d", c.Laddr.IP, c.Laddr.Port, c.Raddr.IP, c.Raddr.Port)
		connMap[key]++
		connDetails[key] = c.Status
	}

	// Convert map to slice for sorting
	type kv struct {
		Key   string
		Count int
		Status string
	}
	var sorted []kv
	for k, v := range connMap {
		sorted = append(sorted, kv{k, v, connDetails[k]})
	}

	// Sort by connection count descending
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Count > sorted[j].Count
	})

	// Pick top N
	var top []ConnMetrics
	for i := 0; i < n && i < len(sorted); i++ {
		top = append(top, ConnMetrics{
			Laddr:  sorted[i].Key,
			Raddr:  "", // could parse out if needed
			Status: sorted[i].Status,
		})
	}

	return top, nil
}
