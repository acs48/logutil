package logutil

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

func TestBufferLoggerRecordsEntries(t *testing.T) {
	l := NewBufferLogger(nil)
	l.Info("a", "hello %d", 1)
	l.Error("b", "boom")

	entries := l.GetEntries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Source != "a" || entries[0].Level != LevelInfo || entries[0].Message != "hello 1" {
		t.Errorf("first entry wrong: %+v", entries[0])
	}
	if entries[0].Timestamp.IsZero() {
		t.Error("entry timestamp not set")
	}
	if entries[1].Source != "b" || entries[1].Level != LevelError || entries[1].Message != "boom" {
		t.Errorf("second entry wrong: %+v", entries[1])
	}
}

func TestBufferLoggerGetEntriesReturnsCopy(t *testing.T) {
	l := NewBufferLogger(nil)
	l.Info("a", "one")
	entries := l.GetEntries()
	entries[0].Message = "mutated"
	if l.GetEntries()[0].Message != "one" {
		t.Error("GetEntries must return a copy that does not alias internal state")
	}
}

func TestBufferLoggerMaxSizeKeepsNewest(t *testing.T) {
	l := NewBufferLoggerWithSize(nil, 3)
	for i := 1; i <= 5; i++ {
		l.Info("s", "msg%d", i)
	}
	if l.Len() != 3 {
		t.Fatalf("expected 3 entries, got %d", l.Len())
	}
	want := []string{"msg3", "msg4", "msg5"}
	for i, e := range l.GetEntries() {
		if e.Message != want[i] {
			t.Errorf("entry %d = %q, want %q", i, e.Message, want[i])
		}
	}
}

func TestBufferLoggerGetEntriesFiltered(t *testing.T) {
	l := NewBufferLogger(nil)
	l.Debug("x", "d")
	l.Info("y", "i")
	l.Warn("x", "w")
	l.Error("z", "e")

	if got := len(l.GetEntriesFiltered(LevelError, nil)); got != 1 {
		t.Errorf("error-only filter: got %d entries, want 1", got)
	}
	if got := len(l.GetEntriesFiltered(LevelWarn, []string{"x"})); got != 1 {
		t.Errorf("warn+x filter: got %d entries, want 1", got)
	}
	if got := len(l.GetEntriesFiltered(LevelInfo, []string{"x", "y"})); got != 2 {
		t.Errorf("info+x,y filter: got %d entries, want 2", got)
	}
}

func TestBufferLoggerGetLast(t *testing.T) {
	l := NewBufferLogger(nil)
	for i := 1; i <= 5; i++ {
		l.Info("s", "msg%d", i)
	}
	last := l.GetLast(2)
	if len(last) != 2 || last[0].Message != "msg4" || last[1].Message != "msg5" {
		t.Errorf("GetLast(2) wrong: %+v", last)
	}
	all := l.GetLast(10)
	if len(all) != 5 {
		t.Errorf("GetLast(10) should return all 5 entries, got %d", len(all))
	}
}

func TestBufferLoggerClear(t *testing.T) {
	l := NewBufferLogger(nil)
	l.Info("s", "x")
	l.Clear()
	if l.Len() != 0 {
		t.Errorf("expected empty buffer after Clear, got %d entries", l.Len())
	}
}

func TestBufferLoggerWithOutput(t *testing.T) {
	var buf bytes.Buffer
	l := NewBufferLoggerWithOutput(&buf, nil)
	l.Warn("mod", "careful")

	out := buf.String()
	if !strings.HasPrefix(out, "[") {
		t.Errorf("expected output to start with a timestamp bracket, got %q", out)
	}
	if !strings.Contains(out, "[WARN] [mod] careful") {
		t.Errorf("expected formatted line, got %q", out)
	}
	if l.Len() != 1 {
		t.Errorf("entry should also be buffered, got %d entries", l.Len())
	}
}

func TestBufferLoggerOutputSwappable(t *testing.T) {
	l := NewBufferLogger(nil)
	var b bytes.Buffer
	l.SetOutput(&b)
	l.Info("s", "routed")
	if !strings.Contains(b.String(), "routed") {
		t.Errorf("output not routed to attached writer: %q", b.String())
	}
	l.SetOutput(nil)
	l.Info("s", "no output target") // must not panic
	if l.Len() != 2 {
		t.Errorf("entries must still be buffered, got %d", l.Len())
	}
}

func TestBufferLoggerFilterDropsEntries(t *testing.T) {
	filter := DefaultFilter()
	filter.MinLevel = LevelWarn
	l := NewBufferLogger(filter)
	l.Info("s", "gone")
	if l.Len() != 0 {
		t.Errorf("info below min level must not be stored, got %d entries", l.Len())
	}
	l.Warn("s", "kept")
	if l.Len() != 1 {
		t.Errorf("warn at min level must be stored, got %d entries", l.Len())
	}
}

func TestBufferLoggerGetSetFilter(t *testing.T) {
	l := NewBufferLogger(nil)
	filter := DefaultFilter()
	filter.MinLevel = LevelError
	l.SetFilter(filter)
	if l.GetFilter() != filter {
		t.Error("GetFilter did not return the filter set via SetFilter")
	}
	l.SetFilter(nil)
	if got := l.GetFilter().MinLevel; got != LevelDebug {
		t.Errorf("nil SetFilter must reset to default filter, got min level %v", got)
	}
}

func TestBufferLoggerConcurrentWritesAndReads(t *testing.T) {
	l := NewBufferLoggerWithSize(nil, 50)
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
			l.GetEntries()
			l.GetLast(5)
			l.Len()
			l.SetFilter(DefaultFilter())
		}
	}()
	wg.Wait()
}
