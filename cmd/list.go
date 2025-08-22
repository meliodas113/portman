package cmd

import (
	"os"
	"strconv"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all running ports",
	Run: func(cmd *cobra.Command, args []string) {
		ports, err := internal.GetListeningPorts()
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		if len(ports) == 0 {
			color.Green("No listening ports found.")
			return
		}

		table := tablewriter.NewTable(os.Stdout,
			tablewriter.WithHeader([]string{"Port", "PID", "User", "Command"}),
		)

		for _, p := range ports {
			portNum, _ := strconv.Atoi(p.Port)
			portColor := color.New(color.FgGreen)
			if portNum < 1024 {
				portColor = color.New(color.FgRed) // Privileged ports in red.
			}
			table.Append([]string{
				portColor.Sprint(p.Port),
				p.PID,
				p.User,
				p.Command,
			})
		}
		table.Render()
	},
}
