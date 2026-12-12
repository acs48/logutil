package logutil

import (
	"bytes"
	"testing"
)

func TestLogLevelString(t *testing.T) {
	cases := []struct {
		level LogLevel
		want  string
	}{
		{LevelDebug, "DEBUG"},
		{LevelInfo, "INFO"},
		{LevelWarn, "WARN"},
		{LevelError, "ERROR"},
		{LevelNone, "NONE"},
		{LogLevel(99), "UNKNOWN"},
		{LogLevel(-1), "UNKNOWN"},
	}
	for _, c := range cases {
		if got := c.level.String(); got != c.want {
			t.Errorf("LogLevel(%d).String() = %q, want %q", int(c.level), got, c.want)
		}
	}
}

func TestParseLogLevel(t *testing.T) {
	cases := []struct {
		in   string
		want LogLevel
	}{
		{"DEBUG", LevelDebug},
		{"debug", LevelDebug},
		{"INFO", LevelInfo},
		{"info", LevelInfo},
		{"WARN", LevelWarn},
		{"warn", LevelWarn},
		{"WARNING", LevelWarn},
		{"ERROR", LevelError},
		{"error", LevelError},
		{"NONE", LevelNone},
		{"none", LevelNone},
		// Unlisted values fall back to LevelInfo.
		{"", LevelInfo},
		{"bogus", LevelInfo},
		{"Debug", LevelInfo},
	}
	for _, c := range cases {
		if got := ParseLogLevel(c.in); got != c.want {
			t.Errorf("ParseLogLevel(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestDefaultFilterAllowsEverything(t *testing.T) {
	f := DefaultFilter()
	if !f.Matches("any", LevelDebug) {
		t.Error("default filter must accept any source at debug level")
	}
}

func TestLogFilterMatches(t *testing.T) {
	cases := []struct {
		name   string
		filter *LogFilter
		source string
		level  LogLevel
		want   bool
	}{
		{
			name:   "below min level dropped",
			filter: &LogFilter{MinLevel: LevelWarn},
			source: "a", level: LevelInfo, want: false,
		},
		{
			name:   "at min level kept",
			filter: &LogFilter{MinLevel: LevelWarn},
			source: "a", level: LevelWarn, want: true,
		},
		{
			name:   "allowed source kept",
			filter: &LogFilter{MinLevel: LevelDebug, AllowedSources: map[string]bool{"a": true}},
			source: "a", level: LevelInfo, want: true,
		},
		{
			name:   "unlisted source dropped when allow list set",
			filter: &LogFilter{MinLevel: LevelDebug, AllowedSources: map[string]bool{"a": true}},
			source: "b", level: LevelError, want: false,
		},
		{
			name:   "blocked source dropped without allow list",
			filter: &LogFilter{MinLevel: LevelDebug, BlockedSources: map[string]bool{"b": true}},
			source: "b", level: LevelError, want: false,
		},
		{
			name:   "block list overrides allow list",
			filter: &LogFilter{MinLevel: LevelDebug, AllowedSources: map[string]bool{"a": true, "b": true}, BlockedSources: map[string]bool{"b": true}},
			source: "b", level: LevelDebug, want: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.filter.Matches(c.source, c.level); got != c.want {
				t.Errorf("Matches(%q, %v) = %v, want %v", c.source, c.level, got, c.want)
			}
		})
	}
}

func TestGlobalLogger(t *testing.T) {
	orig := GetGlobalLogger()
	defer SetGlobalLogger(orig)

	// A nil global logger is replaced by a discard logger, never nil.
	SetGlobalLogger(nil)
	if GetGlobalLogger() == nil {
		t.Fatal("GetGlobalLogger() returned nil after reset")
	}

	var buf bytes.Buffer
	logger := NewSimpleLoggerNoTimestamp(&buf, DefaultFilter())
	SetGlobalLogger(logger)
	if GetGlobalLogger() != logger {
		t.Error("GetGlobalLogger() did not return the logger set via SetGlobalLogger")
	}

	Info("mod", "via global")
	Debug("mod", "d")
	Warn("mod", "w")
	Error("mod", "e")
	Log("mod", LevelDebug, "l")

	want := "[INFO] [mod] via global\n[DEBUG] [mod] d\n[WARN] [mod] w\n[ERROR] [mod] e\n[DEBUG] [mod] l\n"
	if got := buf.String(); got != want {
		t.Errorf("package-level logging wrote %q, want %q", got, want)
	}
}
