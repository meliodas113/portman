package cmd

import (
	"fmt"
	"time"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	watchInterval time.Duration
	watchPort     string
	watchCount    int
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch ports for changes in real-time",
	Long: `Watch ports for changes in real-time.
	
Examples:
  portman watch                    # Watch all ports every 5 seconds
  portman watch --interval 2s     # Watch every 2 seconds
  portman watch --port 8080       # Watch specific port
  portman watch --count 10        # Watch for 10 iterations`,
	Run: func(cmd *cobra.Command, args []string) {
		color.Cyan("Starting port monitoring...")
		color.White("Press Ctrl+C to stop\n")

		iteration := 0
		lastPorts := make(map[string]internal.PortInfo)

		ticker := time.NewTicker(watchInterval)
		defer ticker.Stop()

		for range ticker.C {
			iteration++
			if watchCount > 0 && iteration > watchCount {
				color.Green("Monitoring completed after %d iterations", watchCount)
				return
			}

			ports, err := internal.GetListeningPorts()
			if err != nil {
				color.Red("Error: %v", err)
				continue
			}

			// Filter by specific port if requested
			if watchPort != "" {
				var filtered []internal.PortInfo
				for _, p := range ports {
					if p.Port == watchPort {
						filtered = append(filtered, p)
					}
				}
				ports = filtered
			}

			// Convert ports slice to map for comparison
			currentPorts := make(map[string]internal.PortInfo)
			for _, p := range ports {
				currentPorts[p.Port] = p
			}

			// Check for changes
			changes := detectChanges(lastPorts, currentPorts)
			if len(changes) > 0 {
				displayChanges(changes, iteration)
			}

			// Update last known state
			lastPorts = currentPorts

			// Show summary
			color.Cyan("[%s] Iteration %d: %d ports monitored",
				time.Now().Format("15:04:05"), iteration, len(ports))
		}
	},
}

func init() {
	watchCmd.Flags().DurationVarP(&watchInterval, "interval", "i", 5*time.Second, "Monitoring interval")
	watchCmd.Flags().StringVarP(&watchPort, "port", "p", "", "Watch specific port only")
	watchCmd.Flags().IntVarP(&watchCount, "count", "c", 0, "Number of iterations to watch (0 = infinite)")
}

type PortChange struct {
	Type    string
	Port    string
	OldInfo internal.PortInfo
	NewInfo internal.PortInfo
}

func detectChanges(oldPorts, newPorts map[string]internal.PortInfo) []PortChange {
	var changes []PortChange

	// Check for new ports
	for port, newInfo := range newPorts {
		if oldInfo, exists := oldPorts[port]; !exists {
			changes = append(changes, PortChange{
				Type:    "NEW",
				Port:    port,
				NewInfo: newInfo,
			})
		} else if oldInfo.PID != newInfo.PID || oldInfo.User != newInfo.User {
			// Check for changes in existing ports
			changes = append(changes, PortChange{
				Type:    "CHANGED",
				Port:    port,
				OldInfo: oldInfo,
				NewInfo: newInfo,
			})
		}
	}

	// Check for closed ports
	for port, oldInfo := range oldPorts {
		if _, exists := newPorts[port]; !exists {
			changes = append(changes, PortChange{
				Type:    "CLOSED",
				Port:    port,
				OldInfo: oldInfo,
			})
		}
	}

	return changes
}

func displayChanges(changes []PortChange, iteration int) {
	color.Yellow("\n=== Changes detected at iteration %d ===", iteration)

	for _, change := range changes {
		switch change.Type {
		case "NEW":
			color.Green("🟢 NEW PORT: %s (PID: %s, User: %s, Process: %s)",
				change.Port, change.NewInfo.PID, change.NewInfo.User, change.NewInfo.ProcessName)
		case "CLOSED":
			color.Red("🔴 CLOSED PORT: %s (was PID: %s, User: %s, Process: %s)",
				change.Port, change.OldInfo.PID, change.OldInfo.User, change.OldInfo.ProcessName)
		case "CHANGED":
			color.Yellow("🟡 CHANGED PORT: %s", change.Port)
			if change.OldInfo.PID != change.NewInfo.PID {
				color.White("  PID: %s → %s", change.OldInfo.PID, change.NewInfo.PID)
			}
			if change.OldInfo.User != change.NewInfo.User {
				color.White("  User: %s → %s", change.OldInfo.User, change.NewInfo.User)
			}
		}
	}
	fmt.Println()
}
