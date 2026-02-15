package log

import (
	"fmt"
	"net"
	"os"

	"golang.org/x/term"
)

// Adds the local system logging entrance point to an existing logger.
// Has no affect when running program interactively.
func (logger *Logger) AddSystemLogger() (err error) {
	isInteractive := term.IsTerminal(int(os.Stdin.Fd()))
	if !isInteractive {
		return
	}
	// Connect to system logging socket once
	logConnection, err := net.Dial("unix", LoggingSocket)
	if err != nil {
		err = fmt.Errorf("failed to connect to %s: %w", LoggingSocket, err)
		return
	}

	logger.mu.Lock()
	logger.outputs = append(logger.outputs, logConnection)
	logger.mu.Unlock()
	return
}
