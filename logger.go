package logutil

import (
	"io"
	"sync"
	"time"
)

// LogLevel represents the priority of a log message
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelNone // Disable all logging
)

func (l LogLevel) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelNone:
		return "NONE"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel parses a string into a LogLevel
func ParseLogLevel(s string) LogLevel {
	switch s {
	case "DEBUG", "debug":
		return LevelDebug
	case "INFO", "info":
		return LevelInfo
	case "WARN", "warn", "WARNING":
		return LevelWarn
	case "ERROR", "error":
		return LevelError
	case "NONE", "none":
		return LevelNone
	default:
		return LevelInfo // Default
	}
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp time.Time
	Source    string
	Level     LogLevel
	Message   string
}

// LogFilter defines filtering criteria for log messages
type LogFilter struct {
	// Minimum level to log (messages below this level are discarded)
	MinLevel LogLevel

	// Source filters: if empty, all sources are allowed
	// If not empty, only these sources are logged
	AllowedSources map[string]bool

	// Source exclusions: sources to exclude even if allowed
	BlockedSources map[string]bool
}

// Matches checks if a log entry matches this filter
func (f *LogFilter) Matches(source string, level LogLevel) bool {
	// Check level first
	if level < f.MinLevel {
		return false
	}

	// If no source filters, allow everything
	if len(f.AllowedSources) == 0 {
		// Check blocked sources
		if len(f.BlockedSources) > 0 && f.BlockedSources[source] {
			return false
		}
		return true
	}

	// Check if source is allowed
	if !f.AllowedSources[source] {
		return false
	}

	// Check if source is blocked
	if len(f.BlockedSources) > 0 && f.BlockedSources[source] {
		return false
	}

	return true
}

// DefaultFilter creates a filter that allows everything
func DefaultFilter() *LogFilter {
	return &LogFilter{
		MinLevel:       LevelDebug,
		AllowedSources: nil, // nil means all
		BlockedSources: nil,
	}
}

// Logger is the main logging interface
type Logger interface {
	// Log a message with the given source and level
	Log(source string, level LogLevel, format string, args ...interface{})

	// Convenience methods
	Debug(source string, format string, args ...interface{})
	Info(source string, format string, args ...interface{})
	Warn(source string, format string, args ...interface{})
	Error(source string, format string, args ...interface{})

	// Filter management
	SetFilter(filter *LogFilter)
	GetFilter() *LogFilter

	// Output management
	SetOutput(w io.Writer)
	GetOutput() io.Writer
}

// Global logger state. globalMu guards access to globalLogger.
var (
	globalLogger Logger
	globalMu     sync.RWMutex
)

// SetGlobalLogger sets the global logger instance
func SetGlobalLogger(logger Logger) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalLogger = logger
}

// GetGlobalLogger returns the global logger instance. On first use, if no
// logger has been set, it initializes a logger that discards all output.
func GetGlobalLogger() Logger {
	globalMu.RLock()
	logger := globalLogger
	globalMu.RUnlock()
	if logger != nil {
		return logger
	}

	globalMu.Lock()
	defer globalMu.Unlock()
	if globalLogger == nil {
		globalLogger = NewSimpleLogger(io.Discard, DefaultFilter())
	}
	return globalLogger
}

// Log is a convenience function for logging with the global logger
func Log(source string, level LogLevel, format string, args ...interface{}) {
	GetGlobalLogger().Log(source, level, format, args...)
}

// Debug logs a debug message
func Debug(source string, format string, args ...interface{}) {
	GetGlobalLogger().Debug(source, format, args...)
}

// Info logs an info message
func Info(source string, format string, args ...interface{}) {
	GetGlobalLogger().Info(source, format, args...)
}

// Warn logs a warning message
func Warn(source string, format string, args ...interface{}) {
	GetGlobalLogger().Warn(source, format, args...)
}

// Error logs an error message
func Error(source string, format string, args ...interface{}) {
	GetGlobalLogger().Error(source, format, args...)
}
