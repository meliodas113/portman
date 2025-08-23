package internal

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/fatih/color"
)

// PortInfo holds details about a port.
type PortInfo struct {
	PID         string
	User        string
	Command     string
	Port        string
	Protocol    string
	LocalAddr   string
	ForeignAddr string
	State       string
	ProcessName string
	StartTime   time.Time
	Node        string
}

// PortScanner interface for different platforms
type PortScanner interface {
	GetListeningPorts() ([]PortInfo, error)
}

// UnixPortScanner for macOS/Linux
type UnixPortScanner struct{}

// WindowsPortScanner for Windows
type WindowsPortScanner struct{}

// getPortScanner returns the appropriate port scanner for the current OS
func getPortScanner() (PortScanner, error) {
	switch runtime.GOOS {
	case "windows":
		return &WindowsPortScanner{}, nil
	case "darwin", "linux":
		return &UnixPortScanner{}, nil
	default:
		return nil, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

// GetListeningPorts runs the appropriate port scanner for the current platform.
func GetListeningPorts() ([]PortInfo, error) {
	scanner, err := getPortScanner()
	if err != nil {
		return nil, fmt.Errorf("platform not supported: %v", err)
	}
	return scanner.GetListeningPorts()
}

// GetListeningPorts implementation for UnixPortScanner
func (u *UnixPortScanner) GetListeningPorts() ([]PortInfo, error) {
	cmd := exec.Command("lsof", "-iTCP", "-sTCP:LISTEN", "-n", "-P")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("lsof command failed. Please ensure you have sufficient permissions. Try running with sudo if needed. Error: %v", err)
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

				// Extract process name from command
				processName := fields[0]
				if idx := strings.Index(processName, "/"); idx != -1 {
					processName = processName[:idx]
				}

				ports = append(ports, PortInfo{
					Command:     fields[0],
					PID:         fields[1],
					User:        fields[2],
					Port:        port,
					Protocol:    "TCP",
					LocalAddr:   fields[8],
					ForeignAddr: "*:*",
					State:       "LISTEN",
					ProcessName: processName,
					Node:        fields[4],
				})
			}
		}
	}
	return ports, nil
}

// GetListeningPorts implementation for WindowsPortScanner
func (w *WindowsPortScanner) GetListeningPorts() ([]PortInfo, error) {
	cmd := exec.Command("netstat", "-an", "-p", "TCP")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("netstat command failed. Please ensure you have sufficient permissions. Error: %v", err)
	}

	var ports []PortInfo
	scanner := bufio.NewScanner(&out)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "LISTENING") {
			fields := strings.Fields(line)
			if len(fields) >= 4 {
				// Parse netstat output format
				localAddr := fields[1]
				state := fields[3]

				// Extract port from local address
				parts := strings.Split(localAddr, ":")
				if len(parts) == 2 {
					port := parts[1]

					ports = append(ports, PortInfo{
						Port:        port,
						Protocol:    "TCP",
						LocalAddr:   localAddr,
						State:       state,
						ProcessName: "Unknown", // Windows netstat doesn't show process info by default
					})
				}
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
			// Get more info: full command line and start time
			if runtime.GOOS != "windows" {
				cmd := exec.Command("ps", "-o", "command,lstart", "-p", p.PID)
				out, err := cmd.Output()
				if err == nil {
					lines := strings.Split(string(out), "\n")
					if len(lines) >= 2 {
						p.Command = strings.TrimSpace(lines[1])
						// Parse start time if available
						if len(lines) >= 3 && strings.TrimSpace(lines[2]) != "" {
							if startTime, err := time.Parse("Mon Jan 2 15:04:05 2006", strings.TrimSpace(lines[2])); err == nil {
								p.StartTime = startTime
							}
						}
					}
				}
			}
			return p, nil
		}
	}
	return PortInfo{}, fmt.Errorf("port %s not found or not listening", port)
}

// ClosePort kills the process using the port with graceful shutdown options.
func ClosePort(port string, graceful bool) error {
	info, err := GetPortInfo(port)
	if err != nil {
		return err
	}

	color.Yellow("Warning: Closing port %s will kill process %s (PID: %s). Continue? (y/n)", port, info.Command, info.PID)
	var response string
	fmt.Scanln(&response)
	if strings.ToLower(response) != "y" {
		return fmt.Errorf("operation cancelled by user")
	}

	var cmd *exec.Cmd
	if graceful {
		// Try graceful shutdown first
		color.Yellow("Attempting graceful shutdown...")
		cmd = exec.Command("sudo", "kill", "-TERM", info.PID)
		err = cmd.Run()
		if err != nil {
			color.Red("Graceful shutdown failed: %v", err)
		} else {
			// Wait a bit for graceful shutdown
			time.Sleep(2 * time.Second)
			// Check if process is still running
			checkCmd := exec.Command("ps", "-p", info.PID)
			if checkCmd.Run() == nil {
				color.Yellow("Process still running, forcing shutdown...")
			} else {
				color.Green("Port %s closed gracefully.", port)
				return nil
			}
		}
	}

	// Force kill if graceful failed or not requested
	cmd = exec.Command("sudo", "kill", "-9", info.PID)
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to kill PID %s: %v", info.PID, err)
	}
	color.Green("Port %s closed successfully.", port)
	return nil
}

// ClosePortDefault is the default close function for backward compatibility
func ClosePortDefault(port string) error {
	return ClosePort(port, false)
}
