package logutil

import (
	"fmt"
	"io"
	"sync"
)

// CallbackLogger calls a provided callback function for each log entry
// Useful for UI integration where you want to handle logs programmatically
type CallbackLogger struct {
	mu     sync.RWMutex
	filter *LogFilter
	// Callback function called for each log entry
	callback func(source string, level LogLevel, message string)
	// Optional secondary logger
	secondary Logger
}

// NewCallbackLogger creates a new CallbackLogger
func NewCallbackLogger(callback func(source string, level LogLevel, message string), filter *LogFilter) *CallbackLogger {
	if filter == nil {
		filter = DefaultFilter()
	}
	return &CallbackLogger{
		filter:    filter,
		callback:  callback,
		secondary: nil,
	}
}

// NewCallbackLoggerWithSecondary creates a new CallbackLogger with a secondary logger
// Logs go to both the callback and the secondary logger
func NewCallbackLoggerWithSecondary(callback func(source string, level LogLevel, message string), filter *LogFilter, secondary Logger) *CallbackLogger {
	logger := NewCallbackLogger(callback, filter)
	logger.secondary = secondary
	return logger
}

func (l *CallbackLogger) log(source string, level LogLevel, format string, args ...interface{}) {
	l.mu.RLock()
	filter := l.filter
	callback := l.callback
	secondary := l.secondary
	l.mu.RUnlock()

	// Check filter (snapshotted under lock to stay race-free with SetFilter)
	if !filter.Matches(source, level) {
		return
	}

	message := fmt.Sprintf(format, args...)

	// Call callback
	if callback != nil {
		callback(source, level, message)
	}

	// Also log to secondary if set
	if secondary != nil {
		secondary.Log(source, level, format, args...)
	}
}

func (l *CallbackLogger) Log(source string, level LogLevel, format string, args ...interface{}) {
	l.log(source, level, format, args...)
}

func (l *CallbackLogger) Debug(source string, format string, args ...interface{}) {
	l.log(source, LevelDebug, format, args...)
}

func (l *CallbackLogger) Info(source string, format string, args ...interface{}) {
	l.log(source, LevelInfo, format, args...)
}

func (l *CallbackLogger) Warn(source string, format string, args ...interface{}) {
	l.log(source, LevelWarn, format, args...)
}

func (l *CallbackLogger) Error(source string, format string, args ...interface{}) {
	l.log(source, LevelError, format, args...)
}

func (l *CallbackLogger) SetFilter(filter *LogFilter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if filter == nil {
		l.filter = DefaultFilter()
	} else {
		l.filter = filter
	}
}

func (l *CallbackLogger) GetFilter() *LogFilter {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.filter
}

func (l *CallbackLogger) SetOutput(w io.Writer) {
	// This logger doesn't have direct output, but we can set it on secondary
	l.mu.RLock()
	secondary := l.secondary
	l.mu.RUnlock()
	if secondary != nil {
		secondary.SetOutput(w)
	}
}

func (l *CallbackLogger) GetOutput() io.Writer {
	// This logger doesn't have direct output, but we can get it from secondary
	l.mu.RLock()
	secondary := l.secondary
	l.mu.RUnlock()
	if secondary != nil {
		return secondary.GetOutput()
	}
	return nil
}
