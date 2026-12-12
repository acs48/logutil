// Command examples demonstrates basic logutil usage: configuring a filter,
// creating a simple logger that writes to stdout, and registering it as the
// global logger so library code anywhere in the program shares this one
// output pipeline.
package main

import (
	"os"

	"github.com/acs48/logutil"
)

func main() {
	filter := logutil.DefaultFilter()
	filter.MinLevel = logutil.LevelInfo

	logger := logutil.NewSimpleLogger(os.Stdout, filter)

	// Set as global logger
	logutil.SetGlobalLogger(logger)

	// Use the logger
	logger.Info("myapp", "Application started")
	logger.Debug("myapp", "This debug message won't show (below INFO level)")
	logger.Warn("myapp", "Warning: configuration file not found, using defaults")

}
