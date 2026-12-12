package logutil

import (
	"bytes"
	"sync/atomic"
	"testing"
)

func TestCallbackLoggerInvokesCallback(t *testing.T) {
	var gotSource string
	var gotLevel LogLevel
	var gotMessage string

	l := NewCallbackLogger(func(source string, level LogLevel, message string) {
		gotSource, gotLevel, gotMessage = source, level, message
	}, nil)

	l.Error("app", "bad %s", "thing")

	if gotSource != "app" || gotLevel != LevelError || gotMessage != "bad thing" {
		t.Errorf("callback received (%q, %v, %q), want (\"app\", ERROR, \"bad thing\")",
			gotSource, gotLevel, gotMessage)
	}
}

func TestCallbackLoggerFilterBlocksCallback(t *testing.T) {
	var count atomic.Int64
	filter := DefaultFilter()
	filter.MinLevel = LevelWarn
	l := NewCallbackLogger(func(string, LogLevel, string) {
		count.Add(1)
	}, filter)

	l.Debug("s", "blocked")
	l.Info("s", "blocked")
	l.Warn("s", "passed")
	l.Error("s", "passed")

	if count.Load() != 2 {
		t.Errorf("callback invoked %d times, want 2", count.Load())
	}
}

func TestCallbackLoggerSecondaryReceivesLogs(t *testing.T) {
	var count atomic.Int64
	backend := NewBufferLogger(nil)
	l := NewCallbackLoggerWithSecondary(func(string, LogLevel, string) {
		count.Add(1)
	}, nil, backend)

	l.Info("s", "both")

	if count.Load() != 1 {
		t.Errorf("callback invoked %d times, want 1", count.Load())
	}
	entries := backend.GetEntries()
	if len(entries) != 1 || entries[0].Message != "both" {
		t.Errorf("secondary did not receive the log: %+v", entries)
	}
}

func TestCallbackLoggerOutputDelegation(t *testing.T) {
	l := NewCallbackLogger(nil, nil)
	if l.GetOutput() != nil {
		t.Error("GetOutput must be nil without a secondary logger")
	}
	l.SetOutput(&bytes.Buffer{}) // no secondary: must be a no-op, not a panic

	backend := NewBufferLogger(nil)
	l2 := NewCallbackLoggerWithSecondary(nil, nil, backend)
	var b bytes.Buffer
	l2.SetOutput(&b)
	if backend.GetOutput() != &b {
		t.Error("SetOutput must be forwarded to the secondary logger")
	}
}

func TestCallbackLoggerLogMethod(t *testing.T) {
	var gotSource string
	var gotLevel LogLevel
	var gotMessage string

	l := NewCallbackLogger(func(source string, level LogLevel, message string) {
		gotSource, gotLevel, gotMessage = source, level, message
	}, nil)

	l.Log("src", LevelWarn, "val %d", 7)

	if gotSource != "src" || gotLevel != LevelWarn || gotMessage != "val 7" {
		t.Errorf("Log delivered (%q, %v, %q), want (\"src\", WARN, \"val 7\")",
			gotSource, gotLevel, gotMessage)
	}
}

func TestCallbackLoggerNilCallbackIsSafe(t *testing.T) {
	l := NewCallbackLogger(nil, nil)
	l.Info("s", "no callback") // must not panic
}

func TestCallbackLoggerSetFilterNilResetsToDefault(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelError
	l := NewCallbackLogger(nil, filter)
	l.SetFilter(nil)
	if got := l.GetFilter().MinLevel; got != LevelDebug {
		t.Errorf("nil SetFilter must reset to default filter, got min level %v", got)
	}
}
