# logutil [![CI](https://github.com/acs48/logutil/actions/workflows/ci.yml/badge.svg)](https://github.com/acs48/logutil/actions/workflows/ci.yml)

A small, dependency-free logging library for Go built around one idea: **in a multi-package project, no package decides where its logs go — only the main application does.**

## Table of Contents

- [Why logutil](#why-logutil)
- [Features](#features)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Standard `log` Compatibility](#standard-log-compatibility)
  - [Package-Level Functions](#package-level-functions)
  - [Instance Logger (`log.New` equivalent)](#instance-logger-lognew-equivalent)
  - [Flags & Constants](#flags--constants)
  - [Migration Guide](#migration-guide)
- [Native logutil API](#native-logutil-api)
  - [Logger Interface](#logger-interface)
  - [Log Levels](#log-levels)
  - [Log Filters](#log-filters)
  - [SimpleLogger](#simplelogger)
  - [BufferLogger](#bufferlogger)
  - [CallbackLogger](#callbacklogger)
- [Global Logger](#global-logger)
- [Examples](#examples)
- [API Reference](#api-reference)

---

## Why logutil

My projects are split across many of my own packages, and each package produces logs along the way. The usual pattern for libraries is a problem: every package configures its own logging — its own logger instance, its own output, its own format — and the application ends up with log lines scattered across streams that cannot be correlated, filtered, or ordered together.

**logutil's answer is a single logging pipeline with fan-in:**

- The logging mechanism is **unique across the whole project**. Every sub-package logs through the shared global logger, tagging each message with the `source` that produced it.
- Sub-packages **never configure anything**. They choose no output, no level, no format — they only emit `source`-tagged messages.
- Only the **main package**, at startup, decides where *all* logs end up: the output writer, the minimum level, and per-source allow/block filtering.
- Result: logs from every inner step of every package appear **in one single place**, in one consistent format, filterable by source — `[timestamp] [LEVEL] [source] message`.

`SetGlobalLogger`, the `source` parameter on every call, and `LogFilter` exist precisely for this model. Everything else in the package supports it.

**Positioning:** there are many excellent Go logging libraries (zap, zerolog, `slog`, ...) aimed at high-performance structured logging. logutil does not compete on that axis. It is deliberately minimal — zero dependencies, a small API surface, plus a standard-`log` compatibility layer — and its reason to exist is the single-pipeline, main-app-decides design described above.

**Status:** this is a personal utility, extracted from my own projects and published in case it proves useful to others. It is not a supported product: there is no support commitment, no roadmap beyond my own needs, and nothing is expected regarding issues or pull requests — I read what comes in, in my own time. What the package does is described completely in this README, every change is tested under the race detector and verified by CI (see the badge), and the full history lives in the [CHANGELOG](CHANGELOG.md). While the version is below 1.0.0 the API may still settle; breaking changes are always recorded there, never smuggled in.

---

## Features

- **Log levels** — `DEBUG`, `INFO`, `WARN`, `ERROR`, `NONE` with configurable minimum level.
- **Source filtering** — Allow or block log messages by source name.
- **Multiple backends** — Choose the logger implementation that fits your use case:
  - **SimpleLogger** — Writes formatted messages to any `io.Writer` (stdout, files, etc.).
  - **BufferLogger** — Stores entries in memory for later retrieval; ideal for UIs and testing.
  - **CallbackLogger** — Invokes a custom callback function per entry; ideal for UI integration.
- **Standard `log` compatibility** — Same `Print*`, `Fatal*`, `Panic*`, `SetFlags`, `SetPrefix`, `SetOutput` API surface as `import "log"`, routed through the same pipeline; see the [behavior notes](#standard-log-compatibility).
- **Thread-safe** — All logger implementations are safe for concurrent use.
- **Extensible** — Implement the `Logger` interface to create custom backends.

---

## Installation

```bash
go get github.com/acs48/logutil
```

---

## Quick Start

```go
package main

import (
    "os"

    "github.com/acs48/logutil"
)

func main() {
    // Create a filter (INFO and above)
    filter := logutil.DefaultFilter()
    filter.MinLevel = logutil.LevelInfo

    // Create a logger that writes to stdout
    logger := logutil.NewSimpleLogger(os.Stdout, filter)

    // Set as the global logger
    logutil.SetGlobalLogger(logger)

    // Use level-specific methods
    logger.Info("main", "Application started")
    logger.Debug("main", "This won't show (below INFO)")
    logger.Warn("main", "Config file not found, using defaults")
    logger.Error("main", "Failed to connect: %s", "timeout")
}
```

---

## Standard `log` Compatibility

This layer mirrors the standard `log` API so existing projects can migrate by replacing `import "log"` with `import "github.com/acs48/logutil"` and `log.` with `logutil.`. Behavior notes:

- The package-level functions (`Println`, `Printf`, ...) resolve `GetGlobalLogger()` **on every call**, so the application can configure its pipeline whenever it likes and std-style logs join it, labeled with the `"stdlog"` source (`SetGlobalStdSource` changes the label; per-instance `SetSource` too).
- Loggers created with `New(out, ...)` or given output via `SetOutput` write their formatted lines **directly** to that writer, like the standard package does — they intentionally bypass the logutil pipeline and never touch the application's sink. Pass a `nil` writer to route them through the backend instead.
- The package-level logger starts with **no header flags** because the logutil backend already stamps timestamp, level and source; set `SetFlags(LstdFlags)` if you want the stdlib header inside the line. `New()` uses exactly the flags you pass it.
- `SetLevel` / `SetGlobalStdLevel` choose the level the Print/Fatal/Panic families log at (default `LevelInfo`).
- `Llongfile` / `Lshortfile` prepend the caller's `file:line` to the header. When both are set, `Lshortfile` wins, as in the standard package.

### Package-Level Functions

| Standard `log` | `logutil` equivalent | Description |
|---|---|---|
| `log.Print(v ...any)` | `logutil.Print(v ...any)` | Log using Sprint-style args |
| `log.Printf(fmt string, v ...any)` | `logutil.Printf(fmt string, v ...any)` | Log a formatted message |
| `log.Println(v ...any)` | `logutil.Println(v ...any)` | Log with trailing newline |
| `log.Fatal(v ...any)` | `logutil.Fatal(v ...any)` | Log then call `os.Exit(1)` |
| `log.Fatalf(fmt string, v ...any)` | `logutil.Fatalf(fmt string, v ...any)` | Log formatted then exit |
| `log.Fatalln(v ...any)` | `logutil.Fatalln(v ...any)` | Log with newline then exit |
| `log.Panic(v ...any)` | `logutil.Panic(v ...any)` | Log then call `panic` |
| `log.Panicf(fmt string, v ...any)` | `logutil.Panicf(fmt string, v ...any)` | Log formatted then panic |
| `log.Panicln(v ...any)` | `logutil.Panicln(v ...any)` | Log with newline then panic |
| `log.Flags() int` | `logutil.Flags() int` | Return current output flags |
| `log.SetFlags(flag int)` | `logutil.SetFlags(flag int)` | Set output flags |
| `log.Prefix() string` | `logutil.Prefix() string` | Return current prefix |
| `log.SetPrefix(prefix string)` | `logutil.SetPrefix(prefix string)` | Set output prefix |
| `log.SetOutput(w io.Writer)` | `logutil.SetOutput(w io.Writer)` | Set output destination |

**Additional logutil-only functions:**

| Function | Description |
|---|---|
| `logutil.SetGlobalStdLevel(level LogLevel)` | Set the default level for Print/Fatal/Panic-family calls on the package-level logger |
| `logutil.SetGlobalStdSource(source string)` | Set the source label for package-level std-style logs (default `"stdlog"`) |

### Instance Logger (`log.New` equivalent)

```go
logger := logutil.New(os.Stdout, "myapp: ", logutil.LstdFlags)
logger.Println("started")
logger.Printf("processing %d items", 100)
logger.SetPrefix("worker: ")
logger.SetFlags(logutil.Ldate | logutil.Lmicroseconds)
```

The returned `*stdLogger` supports all `*log.Logger` methods, plus level-specific variants:

| Method | Description |
|---|---|
| `Debug(v ...any)` / `Debugf` / `Debugln` | Log at `LevelDebug` |
| `Info(v ...any)` / `Infof` / `Infoln` | Log at `LevelInfo` |
| `Warn(v ...any)` / `Warnf` / `Warnln` | Log at `LevelWarn` |
| `Error(v ...any)` / `Errorf` / `Errorln` | Log at `LevelError` |
| `SetLevel(level LogLevel)` | Set default level for Print/Fatal/Panic-family calls |
| `SetSource(source string)` | Set the source label used when routing through a backend |

**Routing to a specific backend:**

```go
backend := logutil.NewBufferLogger(logutil.DefaultFilter())
logger := logutil.WithBackend(backend, nil, "myapp: ", logutil.LstdFlags)
logger.Println("this goes to the buffer")
```

Passing a `nil` writer to `New` or `WithBackend` routes the logger's messages through the backend instead of writing directly — combine with `SetSource` to give a sub-package its own label while sharing the application's pipeline.

### Flags & Constants

The following constants mirror the standard `log` package:

| Constant | Description |
|---|---|
| `logutil.Ldate` | Append date: `2006-01-02` |
| `logutil.Ltime` | Append time: `15:04:05` |
| `logutil.Lmicroseconds` | Microsecond resolution: `15:04:05.000000` |
| `logutil.Llongfile` | Full file name and line number |
| `logutil.Lshortfile` | Final file name element and line number |
| `logutil.LUTC` | Use UTC instead of local timezone |
| `logutil.Lmsgprefix` | Move the "flag" field before the message |
| `logutil.Lquotespace` | (Historical; no effect) |
| `logutil.LstdFlags` | Default: `Ldate \| Ltime` |

### Migration Guide

**Before** (using standard library):

```go
package main

import (
    "log"
    "os"
)

func main() {
    log.SetFlags(log.Ldate | log.Ltime)
    log.SetPrefix("myapp: ")
    log.Println("Hello, world!")
    log.Printf("Value: %d", 42)
}
```

**After** (using logutil):

```go
package main

import (
    "os"

    "github.com/acs48/logutil"
)

func main() {
    // Set up your preferred backend
    filter := logutil.DefaultFilter()
    filter.MinLevel = logutil.LevelInfo
    logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, filter))

    // Use the standard log API — same calls, different import
    logutil.SetFlags(logutil.Ldate | logutil.Ltime)
    logutil.SetPrefix("myapp: ")
    logutil.Println("Hello, world!")
    logutil.Printf("Value: %d", 42)
}
```

For package-level usage, the only changes required are:
1. Replace `import "log"` with `import "github.com/acs48/logutil"`
2. Replace `log.` with `logutil.` throughout your code

Code that constructs its own logger with `log.New(...)` keeps stdlib semantics — it writes to the writer it was given, not to the logutil pipeline. Pass a `nil` writer and add a `SetSource` label if those instances should join the application's pipeline instead.

---

## Native logutil API

### Logger Interface

All logger implementations conform to this interface:

```go
type Logger interface {
    Log(source string, level LogLevel, format string, args ...interface{})
    Debug(source string, format string, args ...interface{})
    Info(source string, format string, args ...interface{})
    Warn(source string, format string, args ...interface{})
    Error(source string, format string, args ...interface{})
    SetFilter(filter *LogFilter)
    GetFilter() *LogFilter
    SetOutput(w io.Writer)
    GetOutput() io.Writer
}
```

### Log Levels

| Level | Constant | Description |
|---|---|---|
| 0 | `LevelDebug` | Detailed debug information |
| 1 | `LevelInfo` | General informational messages |
| 2 | `LevelWarn` | Warning conditions |
| 3 | `LevelError` | Error conditions |
| 4 | `LevelNone` | Disable all logging |

Parse levels from strings:

```go
level := logutil.ParseLogLevel("DEBUG") // returns LevelDebug
```

### Log Filters

`LogFilter` controls which messages are logged:

```go
filter := logutil.DefaultFilter()
filter.MinLevel = logutil.LevelWarn

// Optional: allow only specific sources
filter.AllowedSources = map[string]bool{
    "solver":  true,
    "mixer":   true,
}

// Optional: block specific sources (overrides AllowedSources)
filter.BlockedSources = map[string]bool{
    "noisy_module": true,
}
```

- **MinLevel** — Messages below this level are discarded.
- **AllowedSources** — If non-empty, only messages from these sources are logged.
- **BlockedSources** — Messages from these sources are always blocked.

### SimpleLogger

Writes formatted messages to any `io.Writer`.

```go
logger := logutil.NewSimpleLogger(os.Stdout, filter)
logger.Info("main", "Server listening on :8080")
logger.Error("db", "Connection failed: %v", err)
```

**Output format:** `[timestamp] [LEVEL] [source] message`

**Constructors:**

| Constructor | Description |
|---|---|
| `NewSimpleLogger(w io.Writer, filter *LogFilter)` | Standard constructor |
| `NewSimpleLoggerWithPrefix(w, filter, prefix string)` | Add a prefix to all messages |
| `NewSimpleLoggerNoTimestamp(w, filter)` | Omit timestamps |

### BufferLogger

Stores log entries in memory for later retrieval. Ideal for testing, UI display, or log inspection.

```go
logger := logutil.NewBufferLogger(filter)
logger.Info("main", "Processing started")
logger.Warn("solver", "Slow convergence")

// Retrieve all entries
entries := logger.GetEntries()
for _, e := range entries {
    fmt.Printf("[%s] %s: %s\n", e.Level, e.Source, e.Message)
}

// Filter by level and/or source
errors := logger.GetEntriesFiltered(logutil.LevelError, nil)
solverLogs := logger.GetEntriesFiltered(logutil.LevelInfo, []string{"solver"})

// Get last N entries
recent := logger.GetLast(10)

// Clear the buffer
logger.Clear()
```

**Constructors:**

| Constructor | Description |
|---|---|
| `NewBufferLogger(filter)` | Unlimited buffer |
| `NewBufferLoggerWithSize(filter, maxSize int)` | Fixed-size ring buffer |
| `NewBufferLoggerWithOutput(w, filter)` | Also writes to an `io.Writer` |

### CallbackLogger

Invokes a callback function for each log entry. Ideal for integrating with UIs or custom log handlers.

```go
callback := func(source string, level logutil.LogLevel, message string) {
    // Custom handling: push to UI, send to API, write to database, etc.
    fmt.Printf("[CB] %s/%s: %s\n", level, source, message)
}

logger := logutil.NewCallbackLogger(callback, filter)
logger.Info("main", "This triggers the callback")
```

**Constructors:**

| Constructor | Description |
|---|---|
| `NewCallbackLogger(callback, filter)` | Callback-only |
| `NewCallbackLoggerWithSecondary(callback, filter, secondary Logger)` | Callback + secondary logger |

---

## Global Logger

Set a global logger once at application startup, then use the package-level convenience functions from anywhere:

```go
func main() {
    filter := logutil.DefaultFilter()
    filter.MinLevel = logutil.LevelInfo
    logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, filter))

    runApp()
}

func runApp() {
    // No need to pass the logger around
    logutil.Info("main", "Starting application")
    logutil.Warn("config", "Missing optional setting: cache_size")
    logutil.Error("network", "Connection refused: %s", "localhost:5432")
}
```

---

## Examples

### Console logging with INFO level

```go
filter := logutil.DefaultFilter()
filter.MinLevel = logutil.LevelInfo
logger := logutil.NewSimpleLogger(os.Stdout, filter)

logger.Debug("main", "Won't appear")
logger.Info("main", "Will appear")
logger.Warn("main", "Warning message")
logger.Error("main", "Error: %s", "something failed")
```

### In-memory log buffer for testing

```go
filter := logutil.DefaultFilter()
logger := logutil.NewBufferLogger(filter)

logger.Info("test", "Step 1")
logger.Error("test", "Step 2 failed")

entries := logger.GetEntries()
// entries[0].Level == LevelInfo
// entries[1].Level == LevelError
```

### Source-based filtering

```go
filter := logutil.DefaultFilter()
filter.MinLevel = logutil.LevelWarn
filter.AllowedSources = map[string]bool{
    "solver":  true,
    "mixer":   true,
}

logger := logutil.NewSimpleLogger(os.Stdout, filter)

logger.Info("other", "Hidden: not in allowed sources")
logger.Warn("solver", "Visible: allowed source + warn level")
logger.Debug("mixer", "Hidden: below WARN level")
```

### Combining backends

```go
// Buffer logger also writes to stdout
stdoutLogger := logutil.NewSimpleLogger(os.Stdout, filter)
bufferLogger := logutil.NewBufferLogger(filter)

// Callback logger that also forwards to a secondary logger
callbackLogger := logutil.NewCallbackLoggerWithSecondary(
    func(source string, level logutil.LogLevel, message string) {
        // Send to UI
    },
    filter,
    stdoutLogger, // secondary
)

logutil.SetGlobalLogger(callbackLogger)
```

### Standard `log` API with level-specific methods

```go
logger := logutil.New(os.Stdout, "myapp: ", logutil.LstdFlags)
logger.SetLevel(logutil.LevelDebug)

logger.Println("standard print")
logger.Debug("debug info")
logger.Warnf("warn: %d retries left", 3)
logger.Errorln("fatal error encountered")
```

---

## API Reference

### Types

| Type | Description |
|---|---|
| `LogLevel` | Integer type representing log priority |
| `LogEntry` | Single log entry (Timestamp, Source, Level, Message) |
| `LogFilter` | Filtering criteria (MinLevel, AllowedSources, BlockedSources) |
| `Logger` | Interface all logger implementations satisfy |
| `SimpleLogger` | Console/file logger |
| `BufferLogger` | In-memory logger |
| `CallbackLogger` | Callback-driven logger |
| `stdLogger` | Standard `log` compatible logger |

### Package-Level Functions

| Function | Description |
|---|---|
| `DefaultFilter() *LogFilter` | Create a filter that allows everything at DEBUG+ |
| `ParseLogLevel(s string) LogLevel` | Parse "DEBUG", "INFO", "WARN", "ERROR", "NONE" |
| `SetGlobalLogger(l Logger)` | Set the global logger instance |
| `GetGlobalLogger() Logger` | Get the global logger instance |
| `Log(source, level, format, args...)` | Log via global logger |
| `Debug/Info/Warn/Error(source, format, args...)` | Level-specific global logging |
| `Print/Printf/Println(v ...any)` | Standard-log-compatible global functions |
| `Fatal/Fatalf/Fatalln(v ...any)` | Standard-log-compatible (exit) |
| `Panic/Panicf/Panicln(v ...any)` | Standard-log-compatible (panic) |
| `Flags() int` | Get package-level output flags |
| `SetFlags(flag int)` | Set package-level output flags |
| `Prefix() string` | Get package-level prefix |
| `SetPrefix(p string)` | Set package-level prefix |
| `SetOutput(w io.Writer)` | Set package-level output |
| `SetGlobalStdLevel(level LogLevel)` | Set default level for stdlog Print/Fatal/Panic-family |
| `SetGlobalStdSource(source string)` | Set source label for package-level stdlog calls |
| `New(out, prefix, flag) *stdLogger` | Create a standard-log-compatible instance |
| `WithBackend(backend, out, prefix, flag) *stdLogger` | Create stdLogger routed to specific backend |
