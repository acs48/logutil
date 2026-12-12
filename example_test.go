package logutil

import (
	"bytes"
	"fmt"
	"os"
)

// Example usage of the logging system

func ExampleSimpleLogger() {
	// Create a logger that outputs to stdout with INFO level
	filter := DefaultFilter()
	filter.MinLevel = LevelInfo

	logger := NewSimpleLogger(os.Stdout, filter)

	// Set as global logger
	SetGlobalLogger(logger)

	// Use the logger
	logger.Info("myapp", "Application started")
	logger.Debug("myapp", "This debug message won't show (below INFO level)")
	logger.Warn("myapp", "Warning: configuration file not found, using defaults")

	// Output format: [timestamp] [LEVEL] [source] message
}

func ExampleBufferLogger() {
	// Create a buffer logger for UI display or testing
	filter := DefaultFilter()
	logger := NewBufferLoggerWithOutput(os.Stdout, filter)

	// Log some messages
	logger.Info("module1", "Processing data")
	logger.Debug("module1", "Debug: variable x = %f", 3.14159)
	logger.Warn("module2", "Slow operation detected")

	// Retrieve entries for display
	entries := logger.GetEntries()
	fmt.Printf("Logged %d entries\n", len(entries))

	// Filter entries by level
	warnEntries := logger.GetEntriesFiltered(LevelWarn, nil)
	fmt.Printf("Warning entries: %d\n", len(warnEntries))
}

func ExampleCallbackLogger() {
	// Create a callback logger for custom handling
	var logOutput bytes.Buffer

	callback := func(source string, level LogLevel, message string) {
		// Custom handling - e.g., send to UI, database, etc.
		fmt.Fprintf(&logOutput, "[%s] %s: %s\n", level, source, message)
	}

	logger := NewCallbackLogger(callback, DefaultFilter())

	logger.Info("app", "Starting")
	logger.Error("app", "An error occurred")

	fmt.Print(logOutput.String())
}

func ExampleLogFilter() {
	// Create a filter that only allows specific sources
	filter := DefaultFilter()
	filter.MinLevel = LevelWarn // Only warnings and above

	// Allow only specific sources
	filter.AllowedSources = map[string]bool{
		"solver":  true,
		"mixer":   true,
		"reactor": true,
	}

	logger := NewSimpleLogger(os.Stdout, filter)

	logger.Info("other", "This won't show - not in allowed sources")
	logger.Warn("solver", "Convergence slow")       // Shows
	logger.Error("reactor", "Temperature exceeded") // Shows
	logger.Debug("mixer", "Flow balance check")     // Won't show (below WARN)
}

func ExampleSetGlobalLogger() {
	// Set up global logger once at application startup
	filter := DefaultFilter()
	filter.MinLevel = LevelInfo
	SetGlobalLogger(NewSimpleLogger(os.Stdout, filter))

	// Use convenience functions from anywhere in the code
	Debug("module", "Debug message")  // Won't show (below INFO)
	Info("module", "Info message")    // Shows
	Warn("module", "Warning message") // Shows
	Error("module", "Error message")  // Shows
}
