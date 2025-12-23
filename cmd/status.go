package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"sort"
	"time"

	"github.com/ajagdish/nate-cli/internal/collector"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current node and network status",
	Run: func(cmd *cobra.Command, args []string) {
		watch, _ := cmd.Flags().GetBool("watch")
		if watch {
			runWatchMode()
		} else {
			metrics, err := collector.CollectSystemMetrics()
			if err != nil {
				fmt.Println("Error collecting metrics:", err)
				return
			}
			printMetrics(metrics, nil)
		}
	},
}

func runWatchMode() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	// Handle Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

	// Keep track of previous network stats for rate calculation
	prevNetwork := make(map[string]*collector.NetMetrics)

	for {
		select {
		case <-ticker.C:
			metrics, err := collector.CollectSystemMetrics()
			if err != nil {
				fmt.Println("Error collecting metrics:", err)
				continue
			}

			clearScreen()
			fmt.Println("NATE — Live System Status")
			fmt.Println("-------------------------")

			printMetrics(metrics, prevNetwork)

			fmt.Println("\nUpdated:", time.Now().Format("15:04:05"))

		case <-sigChan:
			fmt.Println("\nExiting watch mode.")
			return
		}
	}
}

func printMetrics(m *collector.SystemMetrics, prev map[string]*collector.NetMetrics) {
	fmt.Printf("CPU Usage:    %.2f%%\n", m.CPUPercent)
	fmt.Printf("Memory Usage: %.2f%% (%d / %d)\n\n",
		m.MemoryPercent,
		m.MemoryUsed,
		m.MemoryTotal,
	)

	// Sort interface names to keep order consistent
	names := make([]string, 0, len(m.Network))
	for name := range m.Network {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		netStats := m.Network[name]
		prevStats, ok := prev[name]
		if !ok {
			prevStats = &collector.NetMetrics{
				BytesSent:     netStats.BytesSent,
				BytesRecv:     netStats.BytesRecv,
				PrevBytesSent: netStats.BytesSent,
				PrevBytesRecv: netStats.BytesRecv,
			}
			prev[name] = prevStats
		}

		sentDelta := netStats.BytesSent - prevStats.PrevBytesSent
		recvDelta := netStats.BytesRecv - prevStats.PrevBytesRecv

		sentRate := float64(sentDelta) / 1024 / 1024
		recvRate := float64(recvDelta) / 1024 / 1024

		prevStats.PrevBytesSent = netStats.BytesSent
		prevStats.PrevBytesRecv = netStats.BytesRecv

		fmt.Printf("Interface %-5s: sending %6.2f MB/s, receiving %6.2f MB/s\n",
			name, sentRate, recvRate)
	}

	fmt.Println("\nTop connections: (not implemented yet)")
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func init() {
	rootCmd.AddCommand(statusCmd)
	statusCmd.Flags().BoolP("watch", "w", false, "Enable live watch mode")
}
