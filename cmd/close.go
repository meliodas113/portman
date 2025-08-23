package cmd

import (
	"os"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	graceful bool
	force    bool
)

var closeCmd = &cobra.Command{
	Use:   "close [port]",
	Short: "Close a running port by killing its process",
	Long: `Close a running port by killing its process.
	
Examples:
  portman close 8080           # Close port with confirmation prompt
  portman close 8080 --graceful # Try graceful shutdown first
  portman close 8080 --force    # Skip confirmation prompt`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		port := args[0]

		// Use graceful shutdown if requested
		useGraceful := graceful

		// If force flag is set, skip confirmation
		if force {
			color.Yellow("Force mode: Skipping confirmation prompt")
		}

		err := internal.ClosePort(port, useGraceful)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}
	},
}

func init() {
	closeCmd.Flags().BoolVarP(&graceful, "graceful", "g", false, "Try graceful shutdown (SIGTERM) before force kill")
	closeCmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation prompt (use with caution)")
}
