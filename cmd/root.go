package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "portman",
	Short: "A powerful CLI tool to manage network ports",
	Long: `Portman helps you list, monitor, and manage network ports with ease.

Features:
  • List all listening ports with detailed information
  • Get comprehensive info about specific ports
  • Close ports with graceful shutdown options
  • Real-time port monitoring and change detection
  • Cross-platform support (macOS, Linux, Windows)
  • Advanced filtering and verbose output options

Examples:
  portman list                    # List all ports
  portman list --verbose          # Show detailed information
  portman info 8080              # Get info about port 8080
  portman close 8080 --graceful  # Close port gracefully
  portman watch --interval 2s    # Monitor ports every 2 seconds
  portman version                # Show version information`,
	Version: Version,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(closeCmd)
	rootCmd.AddCommand(watchCmd)
	rootCmd.AddCommand(versionCmd)
}
