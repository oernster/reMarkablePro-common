package runtime

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSystemClockIsNow(t *testing.T) {
	t.Parallel()
	if d := time.Since(SystemClock{}.Now()); d < 0 || d > time.Minute {
		t.Errorf("clock off by %v", d)
	}
}

// An age across the tablet's sleep counts the sleep.
func TestSystemClockGoesByTheClockAlone(t *testing.T) {
	t.Parallel()
	if now := (SystemClock{}).Now(); now != now.Round(0) {
		t.Errorf("%v keeps a reading that stands still during sleep", now)
	}
}

func TestLogWritesEachLineOnceToTheFile(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "logs", "dashboard.log")
	l, err := OpenLog(p)
	if err != nil {
		t.Fatalf("OpenLog: %v", err)
	}
	l.Printf("hello %d", 1)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	if strings.Count(string(raw), "hello 1") != 1 {
		t.Errorf("file %q", raw)
	}
}

func TestLogRotatesAnOversizedFile(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "dashboard.log")
	_ = os.WriteFile(p, bytes.Repeat([]byte("x"), MaxLogBytes+1), 0o644)
	l, err := OpenLog(p)
	if err != nil {
		t.Fatalf("OpenLog: %v", err)
	}
	defer l.Close()
	if info, err := os.Stat(p + ".1"); err != nil || info.Size() != MaxLogBytes+1 {
		t.Errorf("old log not moved aside: %v", err)
	}
	if info, _ := os.Stat(p); info.Size() != 0 {
		t.Errorf("new log size %d", info.Size())
	}
}

func TestOpenLogFailures(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "plain")
	_ = os.WriteFile(file, nil, 0o644)
	if _, err := OpenLog(filepath.Join(file, "x.log")); err == nil {
		t.Error("log beneath a file accepted")
	}
	dir := t.TempDir()
	if _, err := OpenLog(dir); err == nil {
		t.Error("a directory as the log accepted")
	}
}
