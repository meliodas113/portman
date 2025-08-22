package cmd

import (
	"fmt"
	"os"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info [port]",
	Short: "Get info about a specific port",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		port := args[0]
		info, err := internal.GetPortInfo(port)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		color.Cyan("Port: %s", info.Port)
		color.Cyan("PID: %s", info.PID)
		color.Cyan("User: %s", info.User)
		color.Cyan("Command: %s", info.Command)
		fmt.Println() // Extra line for readability.
	},
}
