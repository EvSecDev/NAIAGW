package global

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

// Sends message to stdout (when run interactively) or system log (if available)
var LogMsg func(format string, a ...any)

// Sets up global logger
// Caller handles connection lifetime if present
func SetupLogMsg() (logConnection net.Conn) {
	isInteractive := term.IsTerminal(int(os.Stdin.Fd()))

	// Connect to system logging socket once
	if !isInteractive {
		var err error
		logConnection, err = net.Dial("unix", LoggingSocket)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to connect to /dev/log: %v\n", err)
		}
	}

	localHostname, _ := os.Hostname() /// Best effort
	if localHostname == "" {
		localHostname = "localhost"
	}

	LogMsg = func(format string, a ...any) {
		message := fmt.Sprintf(format, a...)

		if !isInteractive && logConnection != nil {
			// Mandatory newline
			if !strings.HasSuffix(message, "\n") {
				message = message + "\n"
			}

			logMessage := fmt.Sprintf("%s %s %s %s", time.Now().Format(time.RFC3339), localHostname, strings.ToLower(ProgName), message)

			_, err := logConnection.Write([]byte(logMessage))
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to send message to %s: %v\n", LoggingSocket, err)
				logConnection.Close()
				logConnection = nil
			}
		}

		fmt.Printf("%s %s", time.Now().Format(time.RFC3339), message)
	}
	return
}
