// Command examples demonstrates the core design of logutil: the main
// package configures logging once, and two sample sub-packages emit logs
// without any configuration of their own — one through the native logutil
// API, the other through the std-compatible API surface. The same calls
// are then made concurrently from multiple goroutines.
package main

import (
	"os"
	"sync"

	"github.com/acs48/logutil"
	"github.com/acs48/logutil/examples/native"
	"github.com/acs48/logutil/examples/stdlog"
)

func main() {
	// The main package is the only one that decides where logs go.
	filter := logutil.DefaultFilter()
	filter.MinLevel = logutil.LevelInfo
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, filter))

	// Synchronous phase: sub-package A (native API, source-tagged) and
	// sub-package B (std-compatible API, the drop-in for import "log").
	native.Work(0)
	stdlog.Work(0)

	// Concurrent phase: both sub-packages log from several goroutines
	// into the same pipeline.
	logutil.Info("main", "starting concurrent work")
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(2)
		go func(n int) {
			defer wg.Done()
			native.Work(n)
		}(i)
		go func(n int) {
			defer wg.Done()
			stdlog.Work(n)
		}(i)
	}
	wg.Wait()
	logutil.Info("main", "concurrent work finished")
}
