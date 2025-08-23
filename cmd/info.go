package cmd

import (
	"fmt"
	"os"
	"time"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info [port]",
	Short: "Get info about a specific port",
	Long: `Get detailed information about a specific port including:
  - Process details (PID, User, Command)
  - Network information (Protocol, Local Address, State)
  - Process information (Start time, Process name)`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		port := args[0]
		info, err := internal.GetPortInfo(port)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		// Display port information in a structured way
		color.Cyan("=== Port Information ===")
		color.White("Port: %s", info.Port)
		color.White("Protocol: %s", info.Protocol)
		color.White("State: %s", info.State)

		color.Cyan("\n=== Network Details ===")
		color.White("Local Address: %s", info.LocalAddr)
		color.White("Foreign Address: %s", info.ForeignAddr)

		color.Cyan("\n=== Process Details ===")
		color.White("PID: %s", info.PID)
		color.White("User: %s", info.User)
		color.White("Process Name: %s", info.ProcessName)

		if info.StartTime != (time.Time{}) {
			color.White("Start Time: %s", info.StartTime.Format("2006-01-02 15:04:05"))
			color.White("Uptime: %s", time.Since(info.StartTime).Round(time.Second))
		}

		color.Cyan("\n=== Command ===")
		color.White("Full Command: %s", info.Command)

		fmt.Println() // Extra line for readability
	},
}
