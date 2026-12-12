// stdlog.go provides compatibility with Go's standard log package.
//
// This file implements the same API as the standard library's log package,
// allowing you to replace:
//
//	import "log"
//
// with:
//
//	import "github.com/acs48/logutil"
//
// and use logutil exactly like the standard log package:
//
//	logutil.Println("hello")
//	logutil.Printf("value: %d", 42)
//	logutil.SetPrefix("myapp: ")
//	logutil.SetFlags(logutil.Ldate | logutil.Ltime)
//
// It also provides logutil.New() and logutil.WithBackend(), which return
// logger values whose methods are API-compatible with *log.Logger.
//
// Behavior notes:
//
//   - Loggers without their own output writer — the package-level logger,
//     or instances created with a nil writer — resolve GetGlobalLogger()
//     on every call, so the application can configure its pipeline at any
//     time. These messages carry the "stdlog" source label, changeable via
//     SetSource or SetGlobalStdSource.
//   - Loggers with an explicit output writer (from New or SetOutput) write
//     their formatted lines directly to it, like the standard package
//     does, bypassing the logutil backend and its filters.
//   - The package-level logger starts with no header flags (flags == 0)
//     because a logutil backend already stamps timestamp, level and
//     source. Instances created with New() use exactly the flags passed to
//     them.
//   - Llongfile / Lshortfile prepend the caller's "file:line" to the
//     header. When both are set, Lshortfile wins, as in the standard
//     package.

package logutil

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// Standard log package flag constants (same values as "log")
// ---------------------------------------------------------------------------

const (
	Ldate         = 1 << iota // the date: 2009-01-23
	Ltime                     // the time: 01:23:23
	Lmicroseconds             // microsecond resolution: 01:23:23.123123
	Llongfile                 // full file name and line number: /a/b/c/d.go:23
	Lshortfile                // final file name element and line number: d.go:23
	LUTC                      // If Ldate or Ltime is set, use UTC rather than the local timezone
	Lmsgprefix                // move the "flag" field before the message
	Lquotespace               // obsolete, here for historical reasons
	LstdFlags     = Ldate | Ltime
)

// ---------------------------------------------------------------------------
// stdLogger – bridges the standard log.Logger API to logutil.Logger
// ---------------------------------------------------------------------------

// stdLogger is API-compatible with *log.Logger from the standard library.
// It routes messages to a logutil.Logger backend, or writes them directly
// to its own output writer when one was provided.
type stdLogger struct {
	mu      sync.Mutex
	out     io.Writer // if non-nil, formatted lines are written directly here
	prefix  string
	flags   int
	level   LogLevel // level used by the Print/Fatal/Panic families
	backend Logger   // pinned backend; nil resolves the global logger at call time
	source  string   // source label used when routing through a backend
}

// newStdLogger creates the package-level stdLogger. No backend is captured
// here; it is resolved on every call so that SetGlobalLogger can be used at
// any point in the program's lifetime.
func newStdLogger() *stdLogger {
	return &stdLogger{
		level:  LevelInfo,
		source: "stdlog",
	}
}

// ---------------------------------------------------------------------------
// Constructors
// ---------------------------------------------------------------------------

// New creates a logger with the given output writer, prefix and flags,
// mirroring log.New(out, prefix, flag). Lines are formatted and written
// directly to out, like the standard package. Passing a nil out routes
// messages through the logutil backend (the global logger, resolved at
// call time) instead.
func New(out io.Writer, prefix string, flag int) *stdLogger {
	return &stdLogger{
		out:    out,
		prefix: prefix,
		flags:  flag,
		level:  LevelInfo,
		source: "stdlog",
	}
}

// WithBackend returns a logger that routes messages to the given logutil
// backend instead of the global logger. A nil backend resolves the global
// logger at call time. An explicit out writer takes precedence over the
// backend (see New).
func WithBackend(backend Logger, out io.Writer, prefix string, flag int) *stdLogger {
	return &stdLogger{
		out:     out,
		prefix:  prefix,
		flags:   flag,
		level:   LevelInfo,
		backend: backend,
		source:  "stdlog",
	}
}

// ---------------------------------------------------------------------------
// Configuration methods – match *log.Logger
// ---------------------------------------------------------------------------

// SetOutput sets the output of the logger. If out is nil, os.Stderr is
// used. Lines written to an explicit output bypass the logutil backend.
func (l *stdLogger) SetOutput(out io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if out == nil {
		out = os.Stderr
	}
	l.out = out
}

// SetFlags sets the output flags for the logger.
func (l *stdLogger) SetFlags(flag int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flags = flag
}

// SetPrefix sets the output prefix for the logger.
func (l *stdLogger) SetPrefix(prefix string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prefix = prefix
}

// SetLevel sets the logutil LogLevel used for messages produced by the
// Print, Fatal and Panic families. Default is LevelInfo. It applies only
// while messages are routed through a logutil backend.
func (l *stdLogger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// SetSource sets the source label attached to messages routed through a
// logutil backend. Defaults to "stdlog". It has no effect while the logger
// writes directly to its own output writer.
func (l *stdLogger) SetSource(source string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.source = source
}

// ---------------------------------------------------------------------------
// Formatting helpers (callers must hold l.mu)
// ---------------------------------------------------------------------------

func (l *stdLogger) header() string {
	var sb strings.Builder

	now := time.Now()
	if l.flags&LUTC != 0 {
		now = now.UTC()
	}

	if l.flags&Ldate != 0 {
		sb.WriteString(now.Format("2006-01-02"))
		if l.flags&Ltime != 0 {
			sb.WriteString(" ")
		}
	}

	if l.flags&Ltime != 0 {
		if l.flags&Lmicroseconds != 0 {
			sb.WriteString(now.Format("15:04:05.000000"))
		} else {
			sb.WriteString(now.Format("15:04:05"))
		}
	}

	if l.flags&(Llongfile|Lshortfile) != 0 {
		if file, line, ok := callerFileLine(); ok {
			if l.flags&Lshortfile != 0 {
				file = file[strings.LastIndexByte(file, '/')+1:]
			}
			if sb.Len() > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(file)
			sb.WriteString(":")
			sb.WriteString(strconv.Itoa(line))
			sb.WriteString(":")
		}
	}

	return sb.String()
}

// stdlogFilePath is the path of this source file, captured at init time, so
// callerFileLine can identify the frames that belong to the std layer.
var stdlogFilePath = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "stdlog.go"
	}
	return file
}()

// callerFileLine returns the file and line of the first stack frame outside
// this file's std-compatibility layer, so the reported caller is the user's
// code whether it calls an instance method or a package-level function.
// Frames inside other files of the same package (for example the native
// API's own helpers) are genuine callers and are not skipped.
func callerFileLine() (string, int, bool) {
	for i := 2; ; i++ {
		_, file, line, ok := runtime.Caller(i)
		if !ok {
			return "", 0, false
		}
		if file != stdlogFilePath {
			return file, line, true
		}
	}
}

func (l *stdLogger) format(s string) string {
	var sb strings.Builder

	if l.flags&Lmsgprefix != 0 {
		sb.WriteString(l.prefix)
	}

	header := l.header()
	if header != "" {
		if sb.Len() > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(header)
	}

	if l.prefix != "" && l.flags&Lmsgprefix == 0 {
		sb.WriteString(l.prefix)
	}

	if sb.Len() > 0 {
		sb.WriteString(" ")
	}

	sb.WriteString(s)
	return sb.String()
}

// ---------------------------------------------------------------------------
// Print family  (uses the configured level; default LevelInfo)
// ---------------------------------------------------------------------------

// Print logs using Sprint-style arguments. Equivalent to log.Print.
func (l *stdLogger) Print(v ...interface{}) {
	l.log(l.level, fmt.Sprint(v...))
}

// Printf logs a formatted message. Equivalent to log.Printf.
func (l *stdLogger) Printf(format string, v ...interface{}) {
	l.log(l.level, fmt.Sprintf(format, v...))
}

// Println logs using Sprintln-style arguments. Equivalent to log.Println.
func (l *stdLogger) Println(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(l.level, msg[:len(msg)-1])
}

// Debug logs at LevelDebug.
func (l *stdLogger) Debug(v ...interface{}) {
	l.log(LevelDebug, fmt.Sprint(v...))
}

// Debugf logs a formatted message at LevelDebug.
func (l *stdLogger) Debugf(format string, v ...interface{}) {
	l.log(LevelDebug, fmt.Sprintf(format, v...))
}

// Debugln logs at LevelDebug.
func (l *stdLogger) Debugln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(LevelDebug, msg[:len(msg)-1])
}

// Info logs at LevelInfo.
func (l *stdLogger) Info(v ...interface{}) {
	l.log(LevelInfo, fmt.Sprint(v...))
}

// Infof logs a formatted message at LevelInfo.
func (l *stdLogger) Infof(format string, v ...interface{}) {
	l.log(LevelInfo, fmt.Sprintf(format, v...))
}

// Infoln logs at LevelInfo.
func (l *stdLogger) Infoln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(LevelInfo, msg[:len(msg)-1])
}

// Warn logs at LevelWarn.
func (l *stdLogger) Warn(v ...interface{}) {
	l.log(LevelWarn, fmt.Sprint(v...))
}

// Warnf logs a formatted message at LevelWarn.
func (l *stdLogger) Warnf(format string, v ...interface{}) {
	l.log(LevelWarn, fmt.Sprintf(format, v...))
}

// Warnln logs at LevelWarn.
func (l *stdLogger) Warnln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(LevelWarn, msg[:len(msg)-1])
}

// Error logs at LevelError.
func (l *stdLogger) Error(v ...interface{}) {
	l.log(LevelError, fmt.Sprint(v...))
}

// Errorf logs a formatted message at LevelError.
func (l *stdLogger) Errorf(format string, v ...interface{}) {
	l.log(LevelError, fmt.Sprintf(format, v...))
}

// Errorln logs at LevelError.
func (l *stdLogger) Errorln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(LevelError, msg[:len(msg)-1])
}

// ---------------------------------------------------------------------------
// Fatal family – logs then calls os.Exit(1)
// ---------------------------------------------------------------------------

// Fatal is equivalent to Print followed by os.Exit(1).
func (l *stdLogger) Fatal(v ...interface{}) {
	l.log(l.level, fmt.Sprint(v...))
	os.Exit(1)
}

// Fatalf is equivalent to Printf followed by os.Exit(1).
func (l *stdLogger) Fatalf(format string, v ...interface{}) {
	l.log(l.level, fmt.Sprintf(format, v...))
	os.Exit(1)
}

// Fatalln is equivalent to Println followed by os.Exit(1).
func (l *stdLogger) Fatalln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(l.level, msg[:len(msg)-1])
	os.Exit(1)
}

// ---------------------------------------------------------------------------
// Panic family – logs then calls panic
// ---------------------------------------------------------------------------

// Panic is equivalent to Print followed by a call to panic.
func (l *stdLogger) Panic(v ...interface{}) {
	s := fmt.Sprint(v...)
	l.log(l.level, s)
	panic(s)
}

// Panicf is equivalent to Printf followed by a call to panic.
func (l *stdLogger) Panicf(format string, v ...interface{}) {
	s := fmt.Sprintf(format, v...)
	l.log(l.level, s)
	panic(s)
}

// Panicln is equivalent to Println followed by a call to panic.
func (l *stdLogger) Panicln(v ...interface{}) {
	s := fmt.Sprintln(v...)
	l.log(l.level, s[:len(s)-1])
	panic(s)
}

// ---------------------------------------------------------------------------
// Internal log dispatch
// ---------------------------------------------------------------------------

// log formats msg with the std-style header and routes it either to the
// logger's own output writer (stdlib semantics) or to a logutil backend.
func (l *stdLogger) log(level LogLevel, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	line := l.format(msg)

	if l.out != nil {
		fmt.Fprintln(l.out, line)
		return
	}

	backend := l.backend
	if backend == nil {
		backend = GetGlobalLogger()
	}
	backend.Log(l.source, level, "%s", line)
}

// ---------------------------------------------------------------------------
// Package-level logger and functions – drop-in replacement for "log"
// ---------------------------------------------------------------------------

var std = newStdLogger()

// Print logs using Sprint-style arguments. Equivalent to log.Print.
func Print(v ...interface{}) { std.Print(v...) }

// Printf logs a formatted message. Equivalent to log.Printf.
func Printf(format string, v ...interface{}) { std.Printf(format, v...) }

// Println logs using Sprintln-style arguments. Equivalent to log.Println.
func Println(v ...interface{}) { std.Println(v...) }

// Fatal is equivalent to Print followed by os.Exit(1). Equivalent to log.Fatal.
func Fatal(v ...interface{}) { std.Fatal(v...) }

// Fatalf is equivalent to Printf followed by os.Exit(1). Equivalent to log.Fatalf.
func Fatalf(format string, v ...interface{}) { std.Fatalf(format, v...) }

// Fatalln is equivalent to Println followed by os.Exit(1). Equivalent to log.Fatalln.
func Fatalln(v ...interface{}) { std.Fatalln(v...) }

// Panic is equivalent to Print followed by a call to panic. Equivalent to log.Panic.
func Panic(v ...interface{}) { std.Panic(v...) }

// Panicf is equivalent to Printf followed by a call to panic. Equivalent to log.Panicf.
func Panicf(format string, v ...interface{}) { std.Panicf(format, v...) }

// Panicln is equivalent to Println followed by a call to panic. Equivalent to log.Panicln.
func Panicln(v ...interface{}) { std.Panicln(v...) }

// Flags returns the output flags for the package-level logger. Equivalent to log.Flags.
func Flags() int {
	std.mu.Lock()
	defer std.mu.Unlock()
	return std.flags
}

// SetFlags sets the output flags for the package-level logger. Equivalent to log.SetFlags.
func SetFlags(flag int) { std.SetFlags(flag) }

// Prefix returns the output prefix for the package-level logger. Equivalent to log.Prefix.
func Prefix() string {
	std.mu.Lock()
	defer std.mu.Unlock()
	return std.prefix
}

// SetPrefix sets the output prefix for the package-level logger. Equivalent to log.SetPrefix.
func SetPrefix(prefix string) { std.SetPrefix(prefix) }

// SetOutput sets the output of the package-level logger. Equivalent to log.SetOutput.
// An explicit output bypasses the logutil backend (see New).
func SetOutput(out io.Writer) { std.SetOutput(out) }

// SetGlobalStdLevel sets the level used by the Print, Fatal and Panic
// families on the package-level logger. Default is LevelInfo.
func SetGlobalStdLevel(level LogLevel) { std.SetLevel(level) }

// SetGlobalStdSource sets the source label used when the package-level
// logger routes messages through a logutil backend. Default is "stdlog".
func SetGlobalStdSource(source string) { std.SetSource(source) }
