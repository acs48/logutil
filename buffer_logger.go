package logutil

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// BufferLogger stores log entries in memory for later retrieval
// Useful for UI applications and testing
type BufferLogger struct {
	mu      sync.RWMutex
	entries []LogEntry
	filter  *LogFilter
	maxSize int // Maximum entries to keep (0 = unlimited)
	// Optional writer to also output to (like stdout)
	output io.Writer
	// Format options
	includeTimestamp bool
	timeFormat       string
}

// NewBufferLogger creates a new BufferLogger
func NewBufferLogger(filter *LogFilter) *BufferLogger {
	if filter == nil {
		filter = DefaultFilter()
	}
	return &BufferLogger{
		entries:          make([]LogEntry, 0),
		filter:           filter,
		maxSize:          0, // unlimited
		includeTimestamp: true,
		timeFormat:       time.RFC3339,
	}
}

// NewBufferLoggerWithSize creates a new BufferLogger with a maximum size
// When the buffer is full, oldest entries are removed
func NewBufferLoggerWithSize(filter *LogFilter, maxSize int) *BufferLogger {
	logger := NewBufferLogger(filter)
	logger.maxSize = maxSize
	return logger
}

// NewBufferLoggerWithOutput creates a new BufferLogger that also outputs to a writer
func NewBufferLoggerWithOutput(w io.Writer, filter *LogFilter) *BufferLogger {
	logger := NewBufferLogger(filter)
	logger.output = w
	return logger
}

func (l *BufferLogger) addEntry(source string, level LogLevel, format string, args ...interface{}) {
	// Check filter (snapshotted under lock to stay race-free with SetFilter)
	l.mu.RLock()
	filter := l.filter
	l.mu.RUnlock()

	if !filter.Matches(source, level) {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Source:    source,
		Level:     level,
		Message:   fmt.Sprintf(format, args...),
	}

	l.mu.Lock()

	// Add entry
	l.entries = append(l.entries, entry)

	// Enforce max size
	if l.maxSize > 0 && len(l.entries) > l.maxSize {
		l.entries = l.entries[len(l.entries)-l.maxSize:]
	}

	// Capture output under the same lock, write outside of it
	output := l.output

	l.mu.Unlock()

	// Also write to output if set
	if output != nil {
		l.writeToOutput(&entry, output)
	}
}

func (l *BufferLogger) writeToOutput(entry *LogEntry, w io.Writer) {
	var sb strings.Builder

	if l.includeTimestamp {
		var ts string
		if l.timeFormat != "" {
			ts = entry.Timestamp.Format(l.timeFormat)
		} else {
			ts = entry.Timestamp.Format(time.RFC3339)
		}
		sb.WriteString(fmt.Sprintf("[%s] ", ts))
	}

	sb.WriteString(fmt.Sprintf("[%s] ", entry.Level.String()))
	if entry.Source != "" {
		sb.WriteString(fmt.Sprintf("[%s] ", entry.Source))
	}
	sb.WriteString(entry.Message)

	if w != nil {
		fmt.Fprintln(w, sb.String())
	}
}

func (l *BufferLogger) Log(source string, level LogLevel, format string, args ...interface{}) {
	l.addEntry(source, level, format, args...)
}

func (l *BufferLogger) Debug(source string, format string, args ...interface{}) {
	l.addEntry(source, LevelDebug, format, args...)
}

func (l *BufferLogger) Info(source string, format string, args ...interface{}) {
	l.addEntry(source, LevelInfo, format, args...)
}

func (l *BufferLogger) Warn(source string, format string, args ...interface{}) {
	l.addEntry(source, LevelWarn, format, args...)
}

func (l *BufferLogger) Error(source string, format string, args ...interface{}) {
	l.addEntry(source, LevelError, format, args...)
}

func (l *BufferLogger) SetFilter(filter *LogFilter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if filter == nil {
		l.filter = DefaultFilter()
	} else {
		l.filter = filter
	}
}

func (l *BufferLogger) GetFilter() *LogFilter {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.filter
}

func (l *BufferLogger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.output = w
}

func (l *BufferLogger) GetOutput() io.Writer {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.output
}

// GetEntries returns a copy of all log entries
func (l *BufferLogger) GetEntries() []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	entries := make([]LogEntry, len(l.entries))
	copy(entries, l.entries)
	return entries
}

// GetEntriesFiltered returns entries matching the given filter
func (l *BufferLogger) GetEntriesFiltered(minLevel LogLevel, sources []string) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var result []LogEntry

	// Create source filter map
	sourceMap := make(map[string]bool)
	for _, s := range sources {
		sourceMap[s] = true
	}

	for _, entry := range l.entries {
		// Check level
		if entry.Level < minLevel {
			continue
		}

		// Check source filter
		if len(sources) > 0 && !sourceMap[entry.Source] {
			continue
		}

		result = append(result, entry)
	}

	return result
}

// Clear removes all log entries
func (l *BufferLogger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make([]LogEntry, 0)
}

// Len returns the number of log entries
func (l *BufferLogger) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.entries)
}

// GetLast returns the last n entries
func (l *BufferLogger) GetLast(n int) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if n >= len(l.entries) {
		entries := make([]LogEntry, len(l.entries))
		copy(entries, l.entries)
		return entries
	}

	entries := make([]LogEntry, n)
	copy(entries, l.entries[len(l.entries)-n:])
	return entries
}
