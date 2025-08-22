package internal

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/fatih/color"
)

// PortInfo holds details about a port.
type PortInfo struct {
	PID     string
	User    string
	Command string
	Port    string
	Node    string
}

// GetListeningPorts runs lsof and parses listening TCP ports.
func GetListeningPorts() ([]PortInfo, error) {
	cmd := exec.Command("lsof", "-iTCP", "-sTCP:LISTEN", "-n", "-P")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run lsof: %v", err)
	}

	var ports []PortInfo
	scanner := bufio.NewScanner(&out)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "LISTEN") {
			fields := strings.Fields(line)
			if len(fields) >= 9 {
				port := fields[8]
				port = strings.TrimPrefix(port, "*:")
				ports = append(ports, PortInfo{
					Command: fields[0],
					PID:     fields[1],
					User:    fields[2],
					Port:    port,
					Node:    fields[4], // FD or something; can expand later.
				})
			}
		}
	}
	return ports, nil
}

// GetPortInfo gets detailed info for a specific port.
func GetPortInfo(port string) (PortInfo, error) {
	ports, err := GetListeningPorts()
	if err != nil {
		return PortInfo{}, err
	}
	for _, p := range ports {
		if p.Port == port {
			// Get more info: full command line.
			cmd := exec.Command("ps", "-o", "command", "-p", p.PID)
			out, err := cmd.Output()
			if err != nil {
				return p, fmt.Errorf("failed to get ps info: %v", err)
			}
			p.Command = strings.TrimSpace(string(out))
			return p, nil
		}
	}
	return PortInfo{}, fmt.Errorf("port %s not found", port)
}

// ClosePort kills the process using the port.
func ClosePort(port string) error {
	info, err := GetPortInfo(port)
	if err != nil {
		return err
	}

	color.Yellow("Warning: Closing port %s will kill process %s (PID: %s). Continue? (y/n)", port, info.Command, info.PID)
	var response string
	fmt.Scanln(&response)
	if strings.ToLower(response) != "y" {
		return fmt.Errorf("operation cancelled")
	}

	// Use sudo kill -9 for safety; may prompt for password.
	cmd := exec.Command("sudo", "kill", "-9", info.PID)
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to kill PID %s: %v", info.PID, err)
	}
	color.Green("Port %s closed successfully.", port)
	return nil
}
