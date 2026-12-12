// Package stdlog is a sample sub-package that logs through the
// std-compatible API surface of logutil, as if it were the standard log
// package, and configures nothing.
package stdlog

import (
	"time"

	"github.com/acs48/logutil"
)

// Work performs a unit of work, logging through the std-compatible
// package-level functions. It is safe to call from multiple goroutines.
func Work(worker int) {
	logutil.Printf("worker %d starting work", worker)
	time.Sleep(time.Duration(12+4*worker) * time.Millisecond) // pretend to work
	logutil.Printf("worker %d computed %d items", worker, 7*worker)
}
