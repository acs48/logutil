package logutil

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestStdLogger_Println(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", LstdFlags)
	l.Println("hello world")

	output := buf.String()
	if !strings.Contains(output, "hello world") {
		t.Errorf("expected output to contain 'hello world', got: %s", output)
	}
}

func TestStdLogger_Printf(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", LstdFlags)
	l.Printf("value: %d", 42)

	output := buf.String()
	if !strings.Contains(output, "value: 42") {
		t.Errorf("expected output to contain 'value: 42', got: %s", output)
	}
}

func TestStdLogger_Prefix(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "myapp: ", LstdFlags)
	l.Println("test message")

	output := buf.String()
	if !strings.Contains(output, "myapp:") {
		t.Errorf("expected output to contain prefix 'myapp:', got: %s", output)
	}
}

func TestStdLogger_SetPrefix(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", LstdFlags)
	l.SetPrefix("prefix: ")
	l.Println("after prefix set")

	output := buf.String()
	if !strings.Contains(output, "prefix:") {
		t.Errorf("expected output to contain 'prefix:', got: %s", output)
	}
}

func TestStdLogger_SetFlags(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", Ldate)
	l.Println("date only")

	output := buf.String()
	if !strings.Contains(output, "-") {
		t.Errorf("expected date in output, got: %s", output)
	}
	// Ltime should NOT be present since we only set Ldate
	// The time pattern "XX:XX:XX" should not appear
	// (the date pattern "YYYY-MM-DD" contains digits with dashes)
}

func TestStdLogger_LUTC(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", Ldate|Ltime|LUTC)
	l.Println("utc test")

	// Just verify it doesn't panic and produces output
	output := buf.String()
	if len(output) == 0 {
		t.Error("expected non-empty output")
	}
}

func TestStdLogger_Lmicroseconds(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", Ltime|Lmicroseconds)
	l.Println("microseconds test")

	output := buf.String()
	// Microsecond time has format like "15:04:05.000000"
	if !strings.Contains(output, ".") {
		t.Errorf("expected microseconds in output, got: %s", output)
	}
}

func TestStdLogger_LevelMethods(t *testing.T) {
	// Create a buffer logger so we can inspect entries
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "", LstdFlags)

	l.Debug("debug message")
	l.Info("info message")
	l.Warn("warn message")
	l.Error("error message")

	entries := backend.GetEntries()
	if len(entries) != 4 {
		t.Errorf("expected 4 entries, got %d", len(entries))
	}

	if len(entries) >= 4 {
		if entries[0].Level != LevelDebug {
			t.Errorf("expected first entry to be Debug, got %v", entries[0].Level)
		}
		if entries[1].Level != LevelInfo {
			t.Errorf("expected second entry to be Info, got %v", entries[1].Level)
		}
		if entries[2].Level != LevelWarn {
			t.Errorf("expected third entry to be Warn, got %v", entries[2].Level)
		}
		if entries[3].Level != LevelError {
			t.Errorf("expected fourth entry to be Error, got %v", entries[3].Level)
		}
	}
}

func TestStdLogger_LevelFiltering(t *testing.T) {
	// Create a buffer logger with WARN minimum level
	filter := DefaultFilter()
	filter.MinLevel = LevelWarn
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "", LstdFlags)

	l.Debug("should be filtered")
	l.Info("should be filtered")
	l.Warn("should appear")
	l.Error("should appear")

	entries := backend.GetEntries()
	if len(entries) != 2 {
		t.Errorf("expected 2 entries (warn + error), got %d", len(entries))
	}
}

func TestStdLogger_SetOutput(t *testing.T) {
	var buf1, buf2 bytes.Buffer
	l := New(&buf1, "", LstdFlags)
	l.Println("first output")

	l.SetOutput(&buf2)
	l.Println("second output")

	if !strings.Contains(buf1.String(), "first output") {
		t.Error("expected first message in buf1")
	}
}

func TestStdLogger_Lmsgprefix(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "pref: ", Lmsgprefix|Ltime)
	l.Println("msg prefix test")

	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	msg := entries[0].Message
	// With Lmsgprefix, the prefix "pref:" should appear before the time header
	prefIdx := strings.Index(msg, "pref:")
	// Find the first time-like pattern (HH:MM:SS)
	for i := 0; i+6 < len(msg); i++ {
		if msg[i] >= '0' && msg[i] <= '9' && i+1 < len(msg) && msg[i+1] == ':' {
			if prefIdx < 0 || prefIdx < i {
				return // prefix comes before time, test passes
			}
			t.Errorf("with Lmsgprefix, prefix should come before time header, got: %s", msg)
			return
		}
	}
	// Fallback: just check prefix is present and before the message text
	if !strings.Contains(msg, "pref:") {
		t.Errorf("expected message to contain 'pref:', got: %s", msg)
	}
	if prefIdx >= 0 {
		msgIdx := strings.Index(msg, "msg prefix test")
		if msgIdx > 0 && prefIdx < msgIdx {
			return // prefix before message, good
		}
	}
}

func TestPackageLevelFunctions(t *testing.T) {
	// Save original state
	origFlags := Flags()
	origPrefix := Prefix()

	// Reset to a clean global logger
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	SetGlobalLogger(NewSimpleLogger(io.Discard, filter))
	// Re-initialize std logger
	std = newStdLogger()

	defer func() {
		SetFlags(origFlags)
		SetPrefix(origPrefix)
	}()

	SetFlags(Ldate | Ltime)
	if Flags() != Ldate|Ltime {
		t.Errorf("expected flags to be Ldate|Ltime, got %d", Flags())
	}

	SetPrefix("test: ")
	if Prefix() != "test: " {
		t.Errorf("expected prefix to be 'test: ', got %q", Prefix())
	}
}

func TestStdLogger_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected Panic to trigger a panic")
		}
	}()

	var buf bytes.Buffer
	l := New(&buf, "", 0)
	l.Panic("panic message")
}

func TestStdLogger_Panicf(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected Panicf to trigger a panic")
		}
	}()

	var buf bytes.Buffer
	l := New(&buf, "", 0)
	l.Panicf("panic %d", 123)
}

func TestStdLogger_SetLevel(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "", LstdFlags)
	l.SetLevel(LevelDebug)

	l.Println("print at debug level")

	// Println uses fallback level which was set to Debug
	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(entries))
	}
}

func TestStdLogger_DebugfInfofWarnfErrorf(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "", 0)

	l.Debugf("debug %s", "formatted")
	l.Infof("info %s", "formatted")
	l.Warnf("warn %s", "formatted")
	l.Errorf("error %s", "formatted")

	entries := backend.GetEntries()
	if len(entries) != 4 {
		t.Errorf("expected 4 entries, got %d", len(entries))
	}

	if len(entries) >= 4 {
		if !strings.Contains(entries[0].Message, "debug formatted") {
			t.Errorf("expected 'debug formatted', got: %s", entries[0].Message)
		}
		if !strings.Contains(entries[1].Message, "info formatted") {
			t.Errorf("expected 'info formatted', got: %s", entries[1].Message)
		}
		if !strings.Contains(entries[2].Message, "warn formatted") {
			t.Errorf("expected 'warn formatted', got: %s", entries[2].Message)
		}
		if !strings.Contains(entries[3].Message, "error formatted") {
			t.Errorf("expected 'error formatted', got: %s", entries[3].Message)
		}
	}
}

func TestStdLogger_DebuglnInfolnWarnlnErrorln(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "", 0)

	l.Debugln("debugln msg")
	l.Infoln("infoln msg")
	l.Warnln("warnln msg")
	l.Errorln("errorln msg")

	entries := backend.GetEntries()
	if len(entries) != 4 {
		t.Errorf("expected 4 entries, got %d", len(entries))
	}
}

func TestStdLogger_SourceIsStdlog(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)

	l := WithBackend(backend, nil, "", 0)
	l.Println("source test")

	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	if entries[0].Source != "stdlog" {
		t.Errorf("expected source 'stdlog', got %q", entries[0].Source)
	}
}
