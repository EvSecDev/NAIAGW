package log

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Shortcut helper for info severity logging
func (logger *Logger) Info(eventVerbosity Verbosity, message string, vars ...any) {
	logger.Write(eventVerbosity, Info, message, vars...)
}

// Shortcut helper for success severity logging
func (logger *Logger) Success(eventVerbosity Verbosity, message string, vars ...any) {
	logger.Write(eventVerbosity, Success, message, vars...)
}

// Shortcut helper for error severity logging
func (logger *Logger) Error(eventVerbosity Verbosity, message string, vars ...any) {
	logger.Write(eventVerbosity, Error, message, vars...)
}

// Entry for logging events.
// If event verbosity level is above the current set logger verbosity level, message will not be recorded.
func (logger *Logger) Write(eventVerbosity Verbosity, eventSeverity Severity, message string, vars ...any) {
	logger.mu.Lock()
	currentVerbosity := logger.Verbosity
	currentTags := logger.Tags
	logger.mu.Unlock()

	if eventVerbosity > currentVerbosity {
		return
	}

	recordTime := time.Now()

	formatted := fmt.Sprintf(message, vars...)
	if !strings.HasSuffix(formatted, "\n") {
		formatted += "\n" // Newlines are mandatory
	}

	var prefix string
	switch eventSeverity {
	case Error:
		prefix = errPrefix
	case Info:
		prefix = infoPrefix
	case Success:
		prefix = sucPrefix
	default:
		prefix = infoPrefix // Force info for non-compliant strings
	}

	var tagPrefix string
	if len(currentTags) > 0 {
		tagPrefix = "[" + strings.Join(currentTags, "/") + "] "
	}

	log := fmt.Sprintf("[%s] %s%s%s",
		padTimestamp(recordTime),
		tagPrefix,
		prefix,
		formatted,
	)

	logger.mu.Lock()
	defer logger.mu.Unlock()
	for _, output := range logger.outputs {
		_, err := fmt.Fprint(output, log)
		if err != nil {
			// Fallback to stderr only
			fmt.Fprint(os.Stderr, log)
			return // Don't attempt further output sinks
		}
	}
}
