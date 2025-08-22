# Portman

A simple Go CLI tool to manage network ports on macOS/Linux.

## Features

- List all listening ports
- Get detailed info about a specific port
- Close ports by killing their processes

## Installation

```bash
go install
```

## Usage

```bash
# List all listening ports
portman list

# Get info about a specific port
portman info 8080

# Close a port (will prompt for confirmation)
portman close 8080

# Show help
portman --help
```

## Requirements

- Go 1.24+
- macOS/Linux with `lsof` and `ps` commands
- Sudo access for closing ports

## Commands

- `list` - Display all listening ports in a table format
- `info <port>` - Show detailed information about a specific port
- `close <port>` - Kill the process using the specified port
