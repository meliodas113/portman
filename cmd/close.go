package cmd

import (
	"os"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var closeCmd = &cobra.Command{
	Use:   "close [port]",
	Short: "Close a running port by killing its process",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		port := args[0]
		err := internal.ClosePort(port)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}
	},
}
