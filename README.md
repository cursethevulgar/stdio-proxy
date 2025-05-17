# stdio-proxy

A lightweight Go utility that acts as a proxy for standard input/output streams, with logging capabilities. This tool is useful for debugging and monitoring communication between processes that use standard streams.

## Features

- Proxies stdin/stdout between the parent process and a child process
- Logs all stdin data for debugging purposes
- Maintains original stderr connection
- Creates log files in a configurable location

## Installation

```bash
go install github.com/yourusername/stdio-proxy@latest
```

Or clone and build manually:

```bash
git clone https://github.com/yourusername/stdio-proxy.git
cd stdio-proxy
go build
```

## Usage

```bash
stdio-proxy <command> [args...]
```

Example:
```bash
stdio-proxy python script.py
```

The proxy will:
1. Create a log file in C:/temp/debug.log
2. Forward all stdin to the specified command
3. Log all stdin data
4. Forward all stdout from the command back to the parent process
5. Directly connect stderr

## Requirements

- Go 1.16 or later
- Windows operating system (for default log path)

## License

MIT License - See LICENSE file for details
