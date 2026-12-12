package logutil

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// SimpleLogger is a basic logger that outputs formatted messages to a Writer
type SimpleLogger struct {
	mu     sync.RWMutex
	output io.Writer
	filter *LogFilter
	// Optional prefix for all messages
	prefix string
	// Include timestamp in output
	includeTimestamp bool
	// Time format for timestamps (empty = default)
	timeFormat string
}

// NewSimpleLogger creates a new SimpleLogger with the given output and filter
func NewSimpleLogger(w io.Writer, filter *LogFilter) *SimpleLogger {
	if w == nil {
		w = os.Stdout
	}
	if filter == nil {
		filter = DefaultFilter()
	}
	return &SimpleLogger{
		output:           w,
		filter:           filter,
		includeTimestamp: true,
		timeFormat:       time.StampMilli,
	}
}

// NewSimpleLoggerWithPrefix creates a new SimpleLogger with a prefix for all messages
func NewSimpleLoggerWithPrefix(w io.Writer, filter *LogFilter, prefix string) *SimpleLogger {
	logger := NewSimpleLogger(w, filter)
	logger.prefix = prefix
	return logger
}

// NewSimpleLoggerNoTimestamp creates a new SimpleLogger without timestamps
func NewSimpleLoggerNoTimestamp(w io.Writer, filter *LogFilter) *SimpleLogger {
	logger := NewSimpleLogger(w, filter)
	logger.includeTimestamp = false
	return logger
}

func (l *SimpleLogger) formatMessage(source string, level LogLevel, format string, args ...interface{}) string {
	var sb strings.Builder

	// Add prefix if set
	if l.prefix != "" {
		sb.WriteString(l.prefix)
		sb.WriteString(" ")
	}

	// Add timestamp if enabled
	if l.includeTimestamp {
		t := time.Now()
		var ts string
		if l.timeFormat != "" {
			ts = t.Format(l.timeFormat)
		} else {
			ts = t.Format(time.StampMilli)
		}
		sb.WriteString(fmt.Sprintf("[%s] ", ts))
	}

	// Add level and source
	sb.WriteString(fmt.Sprintf("[%s] ", level.String()))
	if source != "" {
		sb.WriteString(fmt.Sprintf("[%s] ", source))
	}

	// Add message
	if len(args) > 0 {
		sb.WriteString(fmt.Sprintf(format, args...))
	} else {
		sb.WriteString(format)
	}

	return sb.String()
}

func (l *SimpleLogger) write(source string, level LogLevel, format string, args ...interface{}) {
	// Check filter (snapshotted under lock to stay race-free with SetFilter)
	l.mu.RLock()
	filter := l.filter
	l.mu.RUnlock()

	if !filter.Matches(source, level) {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.output == nil {
		return
	}

	msg := l.formatMessage(source, level, format, args...)
	fmt.Fprintln(l.output, msg)
}

func (l *SimpleLogger) Log(source string, level LogLevel, format string, args ...interface{}) {
	l.write(source, level, format, args...)
}

func (l *SimpleLogger) Debug(source string, format string, args ...interface{}) {
	l.write(source, LevelDebug, format, args...)
}

func (l *SimpleLogger) Info(source string, format string, args ...interface{}) {
	l.write(source, LevelInfo, format, args...)
}

func (l *SimpleLogger) Warn(source string, format string, args ...interface{}) {
	l.write(source, LevelWarn, format, args...)
}

func (l *SimpleLogger) Error(source string, format string, args ...interface{}) {
	l.write(source, LevelError, format, args...)
}

func (l *SimpleLogger) SetFilter(filter *LogFilter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if filter == nil {
		l.filter = DefaultFilter()
	} else {
		l.filter = filter
	}
}

func (l *SimpleLogger) GetFilter() *LogFilter {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.filter
}

func (l *SimpleLogger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if w == nil {
		l.output = os.Stdout
	} else {
		l.output = w
	}
}

func (l *SimpleLogger) GetOutput() io.Writer {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.output
}
