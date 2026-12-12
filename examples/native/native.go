// Package native is a sample sub-package that logs through logutil's
// native API, tagging every message with its source and configuring
// nothing — the application owns the pipeline.
package native

import (
	"time"

	"github.com/acs48/logutil"
)

// Work performs a unit of work, logging progress through the global logger.
// It is safe to call from multiple goroutines.
func Work(worker int) {
	logutil.Debug("native", "worker %d starting work", worker) // dropped: below the app's INFO level
	logutil.Info("native", "worker %d processing dataset", worker)
	time.Sleep(time.Duration(10+5*worker) * time.Millisecond) // pretend to work
	logutil.Warn("native", "worker %d step took longer than expected", worker)
}
