package main

import (
	"bufio"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	logPath := filepath.Join("c:/", "temp")
	if err := os.MkdirAll(logPath, 0755); err != nil {
		log.Fatal("Failed to create log directory:", err)
	}

	logFile, err := os.OpenFile(filepath.Join(logPath, "debug.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("Failed to open log file:", err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "", log.LstdFlags)
	if len(os.Args) < 2 {
		logger.Fatalf("Usage: %s <command> [args...]", os.Args[0])
	}

	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	subStdin, err := cmd.StdinPipe()
	if err != nil {
		logger.Fatal(err)
	}

	subStdout, err := cmd.StdoutPipe()
	if err != nil {
		logger.Fatal(err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		logger.Fatal(err)
	}

	go relayStdin(subStdin, logger)
	go relayStdout(subStdout)

	if err := cmd.Wait(); err != nil {
		logger.Printf("Process exited: %v", err)
	}
}

func relayStdin(w io.WriteCloser, logger *log.Logger) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Bytes()
		logger.Printf("[STDIN] %s", line)
		w.Write(line)
		w.Write([]byte("\n"))
	}
	w.Close()
}

func relayStdout(r io.Reader) {
	io.Copy(os.Stdout, r)
}
