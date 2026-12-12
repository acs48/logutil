// Package logutil provides a single logging pipeline for multi-package
// applications.
//
// The design rule is simple: sub-packages never decide where their logs go.
// They log through the shared global logger, tagging every message with the
// source that produced it:
//
//	logutil.Info("solver", "converged in %d steps", n)
//
// Only the main package configures logging, once, at startup:
//
//	filter := logutil.DefaultFilter()
//	filter.MinLevel = logutil.LevelInfo
//	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, filter))
//
// With that in place, every message from every package lands in one place,
// in one consistent format — [timestamp] [LEVEL] [source] message — and is
// filtered by level and source through the single LogFilter the application
// configured.
//
// Until a global logger is set, logs are discarded (io.Discard): a library
// should not write anywhere unless the application explicitly asks it to.
//
// Three backends implement the Logger interface:
//
//   - SimpleLogger — writes formatted messages to any io.Writer.
//   - BufferLogger — keeps entries in memory for UIs and tests.
//   - CallbackLogger — invokes a callback per entry for UI integration.
//
// The package also mirrors the standard library's log package API
// (Print/Printf/Println, flags, prefix); those calls join the same global
// pipeline and are labeled with the "stdlog" source. See the README for
// behavior notes on this compatibility layer.
//
// All Logger implementations are safe for concurrent use.
package logutil
