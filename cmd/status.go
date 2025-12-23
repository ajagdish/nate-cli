package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/ajagdish/nate-cli/internal/collector"
	"github.com/spf13/cobra"
)

// watchFlag determines whether to show live stats
var watchFlag bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current node and network status",
	Run: func(cmd *cobra.Command, args []string) {
		if watchFlag {
			runWatchMode()
		} else {
			showMetrics()
		}
	},
}

func showMetrics() {
	metrics, err := collector.CollectSystemMetrics()
	if err != nil {
		fmt.Println("Error collecting metrics:", err)
		return
	}

	printMetrics(metrics)
}

func runWatchMode() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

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
			printMetrics(metrics)
			fmt.Println("Updated:", time.Now().Format("15:04:05"))

		case <-sigChan:
			fmt.Println("\nExiting watch mode.")
			return
		}
	}
}

func printMetrics(m *collector.SystemMetrics) {
	fmt.Printf("CPU Usage:    %.2f%%\n", m.CPUPercent)
	fmt.Printf("Memory Usage: %.2f%% (%d / %d)\n",
		m.MemoryPercent,
		m.MemoryUsed,
		m.MemoryTotal,
	)
	fmt.Println("\nNetwork Interfaces:")
	for _, ni := range m.NetStats {
		fmt.Printf(" - %s: BytesSent=%d, BytesRecv=%d, PacketsSent=%d, PacketsRecv=%d\n",
			ni.Name, ni.BytesSent, ni.BytesRecv, ni.PacketsSent, ni.PacketsRecv)
	}
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func init() {
	statusCmd.Flags().BoolVarP(&watchFlag, "watch", "w", false, "Show live updating stats")
	rootCmd.AddCommand(statusCmd)
}
