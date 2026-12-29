package testkit

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
)

// Frame is a frame of a size that says what was drawn in place of the
// drawing, for Screen to record.
func Frame(width, height int, format string, args ...any) *image.RGBA {
	return &image.RGBA{Pix: fmt.Appendf(nil, format, args...), Rect: image.Rect(0, 0, width, height)}
}

// Sees waits for a frame holding every part, passing over any before it.
func (s *Screen) Sees(t *testing.T, parts ...string) Shown {
	t.Helper()
	const most = 40
	var passed []string
	for range most {
		f := s.Wait(t)
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(f.Kind, p) }) {
			return f
		}
		passed = append(passed, f.Kind)
		t.Logf("passed %s", f.Kind)
	}
	t.Fatalf("no frame holds %q; saw %q", parts, passed)
	return Shown{}
}

// TurnsMenu turns the tablet while the menu is open over page: the next frame is the menu
// over that page, turned with it.
func (s *Screen) TurnsMenu(t *testing.T, to surface.Layout, page string) {
	t.Helper()
	s.Turn(t, to)
	if f := s.Wait(t); f.Layout != to || !strings.HasPrefix(f.Kind, "menu over "+page) {
		t.Errorf("turned to %s the menu over %q is %q in %s", to, page, f.Kind, f.Layout)
	}
}

// TapIn is a finger lifted in the middle of r.
func (s *Screen) TapIn(r image.Rectangle) { s.Tap(r.Min.Add(r.Size().Div(2))) }

// Eventually waits for something done beside the run loop.
func Eventually(t *testing.T, what string, holds func() bool) {
	t.Helper()
	const pause = time.Millisecond
	for deadline := time.Now().Add(WaitLimit); !holds(); time.Sleep(pause) {
		if time.Now().After(deadline) {
			t.Fatalf("never saw %s", what)
		}
	}
}

// Stopped waits for a run loop to end, which done says it has.
func Stopped(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(WaitLimit):
		t.Fatal("the app did not stop")
	}
}

// Log keeps what an app logs.
type Log struct {
	mu    sync.Mutex
	lines []string
}

// Printf is the app's logger.
func (l *Log) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// Says reports whether a line holds part.
func (l *Log) Says(part string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.ContainsFunc(l.lines, func(s string) bool { return strings.Contains(s, part) })
}
