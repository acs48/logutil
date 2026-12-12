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
// Status: experimental. This layer is an unfinished attempt with known
// issues; see the "Standard log Compatibility" section of the README for
// the current limitations. The native logutil API is the supported surface.

package logutil

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// Standard log package flag constants (same values as "log")
// ---------------------------------------------------------------------------

const (
	Ldate         = 1 << iota     // the date: 2009-01-23
	Ltime                         // the time: 01:23:23
	Lmicroseconds                 // microsecond resolution: 01:23:23.123123
	Llongfile                     // full file name and line number: /a/b/c/d.go:23
	Lshortfile                    // final file name element and line number: d.go:23
	LUTC                          // If Ldate or Ltime is set, use UTC rather than the local timezone
	Lmsgprefix                    // move the "flag" field before the message
	Lquotespace                   // obsolete, here for historical reasons
	LstdFlags     = Ldate | Ltime // standard default flags
)

// ---------------------------------------------------------------------------
// stdLogger – bridges the standard log.Logger API to logutil.Logger
// ---------------------------------------------------------------------------

// stdLogger is API-compatible with *log.Logger from the standard library.
// It delegates all logging to an underlying logutil.Logger.
type stdLogger struct {
	mu       sync.Mutex
	out      io.Writer // if non-nil, overrides the backend's output
	prefix   string
	flags    int
	level    LogLevel
	fallback LogLevel // level used when the caller doesn't specify one
	backend  Logger   // the real logutil logger
}

// newStdLogger creates a stdLogger that wraps the global logger.
func newStdLogger() *stdLogger {
	return &stdLogger{
		flags:    LstdFlags,
		level:    LevelInfo,
		fallback: LevelInfo,
		backend:  GetGlobalLogger(),
	}
}

// ---------------------------------------------------------------------------
// Constructor – matches log.New(out, prefix, flag)
// ---------------------------------------------------------------------------

// New creates a new stdLogger that writes to out, uses the supplied prefix,
// and records the date and/or time according to flag.
//
// This is a direct analogue of log.New(out, prefix, flag).
func New(out io.Writer, prefix string, flag int) *stdLogger {
	return &stdLogger{
		out:      out,
		prefix:   prefix,
		flags:    flag,
		level:    LevelInfo,
		fallback: LevelInfo,
		backend:  GetGlobalLogger(),
	}
}

// WithBackend returns a new stdLogger configured to route messages to the
// given logutil.Logger instead of the global one.
func WithBackend(backend Logger, out io.Writer, prefix string, flag int) *stdLogger {
	return &stdLogger{
		out:      out,
		prefix:   prefix,
		flags:    flag,
		level:    LevelInfo,
		fallback: LevelInfo,
		backend:  backend,
	}
}

// ---------------------------------------------------------------------------
// Configuration methods – match *log.Logger
// ---------------------------------------------------------------------------

// SetOutput sets the output of the logger. If out is nil, os.Stderr is used.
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

// SetLevel sets the logutil LogLevel used for messages produced by
// Print/Printf/Println (the "info" family). Default is LevelInfo.
func (l *stdLogger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// ---------------------------------------------------------------------------
// Formatting helpers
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

	return sb.String()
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
// Print family  (maps to the internal fallback level — SetLevel fix pending, see README)
// ---------------------------------------------------------------------------

// Print logs using Println-style arguments. Equivalent to log.Print.
func (l *stdLogger) Print(v ...interface{}) {
	msg := fmt.Sprint(v...)
	l.log(l.fallback, msg)
}

// Printf logs a formatted message. Equivalent to log.Printf.
func (l *stdLogger) Printf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	l.log(l.fallback, msg)
}

// Println logs using Println-style arguments. Equivalent to log.Println.
func (l *stdLogger) Println(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	msg = msg[:len(msg)-1] // trim trailing newline added by Sprintln
	l.log(l.fallback, msg)
}

// Debug logs at LevelDebug.
func (l *stdLogger) Debug(v ...interface{}) {
	msg := fmt.Sprint(v...)
	l.log(LevelDebug, msg)
}

// Debugf logs a formatted message at LevelDebug.
func (l *stdLogger) Debugf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	l.log(LevelDebug, msg)
}

// Debugln logs at LevelDebug.
func (l *stdLogger) Debugln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	msg = msg[:len(msg)-1]
	l.log(LevelDebug, msg)
}

// Info logs at LevelInfo.
func (l *stdLogger) Info(v ...interface{}) {
	msg := fmt.Sprint(v...)
	l.log(LevelInfo, msg)
}

// Infof logs a formatted message at LevelInfo.
func (l *stdLogger) Infof(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	l.log(LevelInfo, msg)
}

// Infoln logs at LevelInfo.
func (l *stdLogger) Infoln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	msg = msg[:len(msg)-1]
	l.log(LevelInfo, msg)
}

// Warn logs at LevelWarn.
func (l *stdLogger) Warn(v ...interface{}) {
	msg := fmt.Sprint(v...)
	l.log(LevelWarn, msg)
}

// Warnf logs a formatted message at LevelWarn.
func (l *stdLogger) Warnf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	l.log(LevelWarn, msg)
}

// Warnln logs at LevelWarn.
func (l *stdLogger) Warnln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	msg = msg[:len(msg)-1]
	l.log(LevelWarn, msg)
}

// Error logs at LevelError.
func (l *stdLogger) Error(v ...interface{}) {
	msg := fmt.Sprint(v...)
	l.log(LevelError, msg)
}

// Errorf logs a formatted message at LevelError.
func (l *stdLogger) Errorf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	l.log(LevelError, msg)
}

// Errorln logs at LevelError.
func (l *stdLogger) Errorln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	msg = msg[:len(msg)-1]
	l.log(LevelError, msg)
}

// ---------------------------------------------------------------------------
// Fatal family – logs then calls os.Exit(1)
// ---------------------------------------------------------------------------

// Fatal is equivalent to Print followed by os.Exit(1).
func (l *stdLogger) Fatal(v ...interface{}) {
	l.log(l.fallback, fmt.Sprint(v...))
	os.Exit(1)
}

// Fatalf is equivalent to Printf followed by os.Exit(1).
func (l *stdLogger) Fatalf(format string, v ...interface{}) {
	l.log(l.fallback, fmt.Sprintf(format, v...))
	os.Exit(1)
}

// Fatalln is equivalent to Println followed by os.Exit(1).
func (l *stdLogger) Fatalln(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	l.log(l.fallback, msg[:len(msg)-1])
	os.Exit(1)
}

// ---------------------------------------------------------------------------
// Panic family – logs then calls panic
// ---------------------------------------------------------------------------

// Panic is equivalent to Print followed by a call to panic.
func (l *stdLogger) Panic(v ...interface{}) {
	s := fmt.Sprint(v...)
	l.log(l.fallback, s)
	panic(s)
}

// Panicf is equivalent to Printf followed by a call to panic.
func (l *stdLogger) Panicf(format string, v ...interface{}) {
	s := fmt.Sprintf(format, v...)
	l.log(l.fallback, s)
	panic(s)
}

// Panicln is equivalent to Println followed by a call to panic.
func (l *stdLogger) Panicln(v ...interface{}) {
	s := fmt.Sprintln(v...)
	l.log(l.fallback, s[:len(s)-1])
	panic(s)
}

// ---------------------------------------------------------------------------
// Internal log dispatch
// ---------------------------------------------------------------------------

func (l *stdLogger) log(level LogLevel, msg string) {
	l.mu.Lock()
	backend := l.backend
	out := l.out
	l.mu.Unlock()

	if out != nil {
		// When the caller set a custom output (via New or SetOutput),
		// temporarily redirect the backend to write there.
		backend.SetOutput(out)
		defer backend.SetOutput(out) // restore is a no-op in practice
	}

	// Use "stdlog" as the source identifier so it can be filtered.
	backend.Log("stdlog", level, "%s", l.format(msg))
}

// ---------------------------------------------------------------------------
// Package-level variables (mirror the standard log package)
// ---------------------------------------------------------------------------

var (
	std   = newStdLogger()
	stdMu sync.RWMutex
)

// ---------------------------------------------------------------------------
// Package-level functions – drop-in replacement for "log"
// ---------------------------------------------------------------------------

// Print logs using Println-style arguments. Equivalent to log.Print.
func Print(v ...interface{}) {
	std.Print(v...)
}

// Printf logs a formatted message. Equivalent to log.Printf.
func Printf(format string, v ...interface{}) {
	std.Printf(format, v...)
}

// Println logs using Println-style arguments. Equivalent to log.Println.
func Println(v ...interface{}) {
	std.Println(v...)
}

// Fatal is equivalent to Print followed by os.Exit(1). Equivalent to log.Fatal.
func Fatal(v ...interface{}) {
	std.Fatal(v...)
}

// Fatalf is equivalent to Printf followed by os.Exit(1). Equivalent to log.Fatalf.
func Fatalf(format string, v ...interface{}) {
	std.Fatalf(format, v...)
}

// Fatalln is equivalent to Println followed by os.Exit(1). Equivalent to log.Fatalln.
func Fatalln(v ...interface{}) {
	std.Fatalln(v...)
}

// Panic is equivalent to Print followed by a call to panic. Equivalent to log.Panic.
func Panic(v ...interface{}) {
	std.Panic(v...)
}

// Panicf is equivalent to Printf followed by a call to panic. Equivalent to log.Panicf.
func Panicf(format string, v ...interface{}) {
	std.Panicf(format, v...)
}

// Panicln is equivalent to Println followed by a call to panic. Equivalent to log.Panicln.
func Panicln(v ...interface{}) {
	std.Panicln(v...)
}

// Flags returns the output flags for the logger. Equivalent to log.Flags.
func Flags() int {
	stdMu.RLock()
	defer stdMu.RUnlock()
	return std.flags
}

// SetFlags sets the output flags for the logger. Equivalent to log.SetFlags.
func SetFlags(flag int) {
	stdMu.Lock()
	defer stdMu.Unlock()
	std.flags = flag
}

// Prefix returns the output prefix for the logger. Equivalent to log.Prefix.
func Prefix() string {
	stdMu.RLock()
	defer stdMu.RUnlock()
	return std.prefix
}

// SetPrefix sets the output prefix for the logger. Equivalent to log.SetPrefix.
func SetPrefix(prefix string) {
	stdMu.Lock()
	defer stdMu.Unlock()
	std.prefix = prefix
}

// SetOutput sets the output of the logger. Equivalent to log.SetOutput.
func SetOutput(out io.Writer) {
	stdMu.Lock()
	defer stdMu.Unlock()
	if out == nil {
		out = os.Stderr
	}
	std.out = out
}

// SetGlobalStdLevel sets the default level used by the Print/Printf/Println
// family on the package-level logger. Default is LevelInfo.
func SetGlobalStdLevel(level LogLevel) {
	stdMu.Lock()
	defer stdMu.Unlock()
	std.level = level
	std.fallback = level
}
