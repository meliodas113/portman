package cmd

import (
	"os"
	"strconv"
	"strings"

	"portman/internal"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var (
	verbose    bool
	interface_ string
	protocol   string
	user       string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all running ports",
	Long: `List all running ports with detailed information.
	
Examples:
  portman list                    # List all ports
  portman list --verbose          # Show additional details
  portman list --interface lo0    # Filter by interface
  portman list --protocol TCP     # Filter by protocol
  portman list --user root        # Filter by user`,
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

		// Apply filters
		filteredPorts := filterPorts(ports)

		if len(filteredPorts) == 0 {
			color.Yellow("No ports match the specified filters.")
			return
		}

		// Create table with appropriate columns
		var headers []string
		if verbose {
			headers = []string{"Port", "PID", "User", "Process", "Protocol", "Local Address", "State"}
		} else {
			headers = []string{"Port", "PID", "User", "Process", "Command"}
		}

		table := tablewriter.NewTable(os.Stdout,
			tablewriter.WithHeader(headers),
		)

		for _, p := range filteredPorts {
			portNum, _ := strconv.Atoi(p.Port)
			portColor := color.New(color.FgGreen)
			if portNum < 1024 {
				portColor = color.New(color.FgRed) // Privileged ports in red
			}

			// Truncate command for display
			displayCmd := p.Command
			if len(displayCmd) > 50 {
				displayCmd = displayCmd[:47] + "..."
			}

			var row []string
			if verbose {
				row = []string{
					portColor.Sprint(p.Port),
					p.PID,
					p.User,
					p.ProcessName,
					p.Protocol,
					p.LocalAddr,
					p.State,
				}
			} else {
				row = []string{
					portColor.Sprint(p.Port),
					p.PID,
					p.User,
					p.ProcessName,
					displayCmd,
				}
			}
			table.Append(row)
		}

		// Add summary
		color.Cyan("\nTotal ports found: %d", len(filteredPorts))
		if len(filteredPorts) != len(ports) {
			color.Yellow("(Filtered from %d total ports)", len(ports))
		}

		table.Render()
	},
}

func init() {
	listCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show additional port details")
	listCmd.Flags().StringVarP(&interface_, "interface", "i", "", "Filter by network interface")
	listCmd.Flags().StringVarP(&protocol, "protocol", "p", "", "Filter by protocol (TCP/UDP)")
	listCmd.Flags().StringVarP(&user, "user", "u", "", "Filter by user")
}

func filterPorts(ports []internal.PortInfo) []internal.PortInfo {
	var filtered []internal.PortInfo

	for _, p := range ports {
		// Interface filter
		if interface_ != "" && !strings.Contains(strings.ToLower(p.LocalAddr), strings.ToLower(interface_)) {
			continue
		}

		// Protocol filter
		if protocol != "" && !strings.EqualFold(p.Protocol, protocol) {
			continue
		}

		// User filter
		if user != "" && !strings.EqualFold(p.User, user) {
			continue
		}

		filtered = append(filtered, p)
	}

	return filtered
}
