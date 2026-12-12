package logutil

import (
	"bytes"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestSimpleLoggerFormatNoTimestamp(t *testing.T) {
	var buf bytes.Buffer
	l := NewSimpleLoggerNoTimestamp(&buf, DefaultFilter())
	l.Info("mod", "hello %s", "world")
	want := "[INFO] [mod] hello world\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSimpleLoggerEmptySource(t *testing.T) {
	var buf bytes.Buffer
	l := NewSimpleLoggerNoTimestamp(&buf, DefaultFilter())
	l.Warn("", "no source")
	want := "[WARN] no source\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSimpleLoggerPrefixAndLevels(t *testing.T) {
	var buf bytes.Buffer
	l := NewSimpleLoggerWithPrefix(&buf, DefaultFilter(), "app:")
	l.includeTimestamp = false
	l.Debug("s", "d")
	l.Warn("s", "w")
	l.Error("s", "e")
	want := "app: [DEBUG] [s] d\napp: [WARN] [s] w\napp: [ERROR] [s] e\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSimpleLoggerIncludesTimestamp(t *testing.T) {
	var buf bytes.Buffer
	l := NewSimpleLogger(&buf, DefaultFilter())
	l.Info("s", "msg")
	out := buf.String()
	if !strings.HasPrefix(out, "[") {
		t.Fatalf("expected output to start with a timestamp bracket, got %q", out)
	}
	if !strings.Contains(out, "[INFO] [s] msg") {
		t.Errorf("expected message core in output, got %q", out)
	}
	if strings.Count(out, "[") < 3 {
		t.Errorf("expected timestamp, level and source brackets, got %q", out)
	}
}

func TestSimpleLoggerLiteralPercentWithoutArgs(t *testing.T) {
	var buf bytes.Buffer
	var l Logger = NewSimpleLoggerNoTimestamp(&buf, DefaultFilter())
	l.Info("s", "100% done")
	if got := buf.String(); !strings.Contains(got, "100% done") {
		t.Errorf("format string without args must be written verbatim, got %q", got)
	}
}

func TestSimpleLoggerMinLevel(t *testing.T) {
	var buf bytes.Buffer
	filter := DefaultFilter()
	filter.MinLevel = LevelWarn
	l := NewSimpleLoggerNoTimestamp(&buf, filter)
	l.Debug("s", "gone")
	l.Info("s", "gone")
	l.Warn("s", "kept")
	want := "[WARN] [s] kept\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSimpleLoggerSourceFiltering(t *testing.T) {
	var buf bytes.Buffer
	filter := DefaultFilter()
	filter.AllowedSources = map[string]bool{"solver": true}
	l := NewSimpleLoggerNoTimestamp(&buf, filter)
	l.Error("other", "dropped")
	l.Warn("solver", "kept")
	want := "[WARN] [solver] kept\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSimpleLoggerSetOutput(t *testing.T) {
	var b1, b2 bytes.Buffer
	l := NewSimpleLoggerNoTimestamp(&b1, DefaultFilter())
	l.Info("s", "one")
	l.SetOutput(&b2)
	l.Info("s", "two")
	if !strings.Contains(b1.String(), "one") || strings.Contains(b1.String(), "two") {
		t.Errorf("first output buffer wrong: %q", b1.String())
	}
	if !strings.Contains(b2.String(), "two") {
		t.Errorf("second output buffer wrong: %q", b2.String())
	}
}

func TestNewSimpleLoggerDefaults(t *testing.T) {
	l := NewSimpleLogger(nil, nil)
	if l.GetOutput() != io.Writer(os.Stdout) {
		t.Errorf("nil writer must default to stdout, got %v", l.GetOutput())
	}
	if got := l.GetFilter().MinLevel; got != LevelDebug {
		t.Errorf("nil filter must default to default filter, got min level %v", got)
	}
}

func TestSimpleLoggerSetOutputNilFallsBackToStdout(t *testing.T) {
	var buf bytes.Buffer
	l := NewSimpleLogger(&buf, DefaultFilter())
	l.SetOutput(nil)
	if l.GetOutput() != io.Writer(os.Stdout) {
		t.Errorf("nil SetOutput must fall back to stdout, got %v", l.GetOutput())
	}
}

func TestSimpleLoggerSetFilterNilResetsToDefault(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelError
	l := NewSimpleLogger(io.Discard, filter)
	l.SetFilter(nil)
	if got := l.GetFilter().MinLevel; got != LevelDebug {
		t.Errorf("nil SetFilter must reset to default filter, got min level %v", got)
	}
}

func TestSimpleLoggerConcurrentWritesAndSetFilter(t *testing.T) {
	l := NewSimpleLogger(io.Discard, DefaultFilter())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				l.Info("s", "msg %d", j)
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 100; j++ {
			l.SetFilter(DefaultFilter())
			l.GetFilter()
			l.GetOutput()
		}
	}()
	wg.Wait()
}
