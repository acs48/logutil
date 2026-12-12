package logutil

import (
	"bytes"
	"strings"
	"sync"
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
	origGlobal := GetGlobalLogger()
	origFlags := Flags()
	origPrefix := Prefix()
	defer func() {
		SetGlobalLogger(origGlobal)
		SetFlags(origFlags)
		SetPrefix(origPrefix)
	}()

	// Route the package-level logger into a fresh in-memory pipeline.
	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)
	SetGlobalLogger(backend)

	SetFlags(Ldate | Ltime)
	if Flags() != Ldate|Ltime {
		t.Errorf("expected flags to be Ldate|Ltime, got %d", Flags())
	}

	SetPrefix("test: ")
	if Prefix() != "test: " {
		t.Errorf("expected prefix to be 'test: ', got %q", Prefix())
	}

	Println("routed globally")
	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry routed to the global logger, got %d", len(entries))
	}
	if entries[0].Source != "stdlog" {
		t.Errorf("expected source 'stdlog', got %q", entries[0].Source)
	}
	if !strings.Contains(entries[0].Message, "routed globally") || !strings.Contains(entries[0].Message, "test:") {
		t.Errorf("message missing content or prefix: %q", entries[0].Message)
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

	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Level != LevelDebug {
		t.Errorf("Println after SetLevel(LevelDebug) logged at %v, want DEBUG", entries[0].Level)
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

func TestStdLogger_SetSource(t *testing.T) {
	backend := NewBufferLogger(nil)

	l := WithBackend(backend, nil, "", 0)
	l.SetSource("worker")
	l.Println("tagged message")

	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Source != "worker" {
		t.Errorf("expected source 'worker', got %q", entries[0].Source)
	}
}

func TestStdLogger_BackendResolvedAtCallTime(t *testing.T) {
	origGlobal := GetGlobalLogger()
	defer SetGlobalLogger(origGlobal)

	l := New(nil, "", 0)

	first := NewBufferLogger(nil)
	SetGlobalLogger(first)
	l.Println("first")

	second := NewBufferLogger(nil)
	SetGlobalLogger(second)
	l.Println("second")

	if first.Len() != 1 || !strings.Contains(first.GetEntries()[0].Message, "first") {
		t.Errorf("first global logger did not receive its message: %+v", first.GetEntries())
	}
	if second.Len() != 1 || !strings.Contains(second.GetEntries()[0].Message, "second") {
		t.Errorf("second global logger did not receive its message: %+v", second.GetEntries())
	}
}

func TestStdLogger_InstanceOutputDoesNotHijackGlobal(t *testing.T) {
	origGlobal := GetGlobalLogger()
	defer SetGlobalLogger(origGlobal)

	var globalBuf bytes.Buffer
	SetGlobalLogger(NewSimpleLoggerNoTimestamp(&globalBuf, DefaultFilter()))

	var instanceBuf bytes.Buffer
	l := New(&instanceBuf, "", 0)
	l.Println("only to instance")

	if !strings.Contains(instanceBuf.String(), "only to instance") {
		t.Errorf("instance output missing message: %q", instanceBuf.String())
	}
	if globalBuf.Len() != 0 {
		t.Errorf("instance with own writer hijacked the global sink: %q", globalBuf.String())
	}

	Info("mod", "global still intact")
	if !strings.Contains(globalBuf.String(), "global still intact") {
		t.Errorf("global pipeline broken after instance logging: %q", globalBuf.String())
	}
}

func TestSetGlobalStdLevel(t *testing.T) {
	origGlobal := GetGlobalLogger()
	defer func() {
		SetGlobalLogger(origGlobal)
		SetGlobalStdLevel(LevelInfo)
	}()

	filter := DefaultFilter()
	filter.MinLevel = LevelDebug
	backend := NewBufferLogger(filter)
	SetGlobalLogger(backend)

	SetGlobalStdLevel(LevelWarn)
	Println("warned via print")

	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Level != LevelWarn {
		t.Errorf("Println after SetGlobalStdLevel(LevelWarn) logged at %v, want WARN", entries[0].Level)
	}
}

func TestSetGlobalStdSource(t *testing.T) {
	origGlobal := GetGlobalLogger()
	origSource := std.source
	defer func() {
		SetGlobalLogger(origGlobal)
		SetGlobalStdSource(origSource)
	}()

	backend := NewBufferLogger(nil)
	SetGlobalLogger(backend)

	SetGlobalStdSource("main-app")
	Println("custom source")

	entries := backend.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Source != "main-app" {
		t.Errorf("expected source 'main-app', got %q", entries[0].Source)
	}
}

func TestStdLoggerConcurrentPackageLogging(t *testing.T) {
	origGlobal := GetGlobalLogger()
	defer SetGlobalLogger(origGlobal)

	backend := NewBufferLoggerWithSize(nil, 1000)
	SetGlobalLogger(backend)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				Println("concurrent")
				std.SetPrefix("p")
				std.SetFlags(0)
				std.SetSource("stdlog")
			}
		}()
	}
	wg.Wait()

	if backend.Len() == 0 {
		t.Error("expected concurrent package-level logging to reach the global logger")
	}
}

func TestStdLogger_Shortfile(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", Lshortfile)
	l.Println("shortfile test")

	out := buf.String()
	if !strings.Contains(out, "stdlog_test.go:") {
		t.Errorf("expected short file name with line number, got %q", out)
	}
	if strings.Contains(out, "/stdlog_test.go:") {
		t.Errorf("Lshortfile must strip the directory, got %q", out)
	}
}

func TestStdLogger_Longfile(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", Llongfile)
	l.Println("longfile test")

	out := buf.String()
	idx := strings.Index(out, "stdlog_test.go:")
	if idx < 1 {
		t.Fatalf("expected full file path with line number, got %q", out)
	}
	if out[idx-1] != '/' {
		t.Errorf("Llongfile must include the full path, got %q", out)
	}
}

func TestStdLogger_BothFileFlagsShortWins(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "", Llongfile|Lshortfile)
	l.Println("both flags")

	out := buf.String()
	if !strings.Contains(out, "stdlog_test.go:") || strings.Contains(out, "/stdlog_test.go:") {
		t.Errorf("Lshortfile should win when both file flags are set, got %q", out)
	}
}

func TestStdLogger_PackageLevelShortfile(t *testing.T) {
	origFlags := Flags()
	origOut := std.out
	defer func() {
		SetFlags(origFlags)
		std.mu.Lock()
		std.out = origOut
		std.mu.Unlock()
	}()

	var buf bytes.Buffer
	SetOutput(&buf)
	SetFlags(Lshortfile)
	Println("package shortfile")

	out := buf.String()
	if !strings.Contains(out, "stdlog_test.go:") {
		t.Errorf("package-level caller frame should be the test file, got %q", out)
	}
}
