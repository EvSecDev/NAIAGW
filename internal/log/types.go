package log

import (
	"io"
	"sync"
)

type Verbosity int
type Severity string

type Logger struct {
	Tags      []string         // Namespace for this logger (broad to specific)
	outputs   []io.WriteCloser // Output sinks - a message is copied and written to each
	Verbosity Verbosity        // Level at which the message should be recorded
	mu        sync.Mutex
}
