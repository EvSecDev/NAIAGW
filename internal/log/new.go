package log

import "io"

// Creates new fresh logger with specific output writers and new tag list.
func New(outputs []io.WriteCloser, namespaceTags []string, logLevel Verbosity) (logger *Logger) {
	if logLevel > VerbosityDebug {
		logLevel = VerbosityDebug
	}
	logger = &Logger{
		Tags:      namespaceTags,
		outputs:   outputs,
		Verbosity: logLevel,
	}
	return
}

// Creates a new child logger that inherits the outputs, verbosity level, and tags from the parent.
// Tags are copied.
func (parent *Logger) NewChild(additionalTags ...string) (child *Logger) {
	newTags := make([]string, 0, len(parent.Tags)+len(additionalTags))
	newTags = append(newTags, parent.Tags...)
	newTags = append(newTags, additionalTags...)

	child = &Logger{
		Tags:      newTags,
		outputs:   parent.outputs,
		Verbosity: parent.Verbosity,
	}
	return
}

// Gracefully shuts down logger output sinks
func (logger *Logger) Close() {
	logger.mu.Lock()
	for _, output := range logger.outputs {
		if output == nil {
			continue
		}
		output.Close()
	}
	logger.mu.Unlock()
}
