package testkit

import (
	"image"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
)

// WaitLimit is how long a test waits for the app before failing.
const WaitLimit = 5 * time.Second

// shownQueue is how many frames may be shown ahead of the test reading them.
const shownQueue = 64

// penQueue is how far the test's pen may run ahead of the app.
const penQueue = 4096

// Shown is a frame as the screen got it: what it was and the layout it was
// drawn in, read off the frame's own shape. A test painter writes a frame's
// kind into its pixels, so Kind says what was drawn.
type Shown struct {
	Kind   string
	Layout surface.Layout
}

// Screen is a tablet screen for an app's run loop (the shared screens.Screen):
// it records the frames shown; the test taps, turns and closes it.
type Screen struct {
	// ShowErr is what Show answers; set it before the app starts.
	ShowErr error

	mu     sync.Mutex
	frames []Shown
	layout surface.Layout
	taps   chan image.Point
	drags  chan surface.Drag
	pens   chan surface.Pen
	hands  chan int
	parts  []image.Rectangle
	quick  bool
	cleans int
	writes bool
	turns  chan struct{}
	closed chan struct{}
	notify chan struct{}
	// read counts the frames Wait has handed back, so each Wait answers the
	// next frame shown rather than the latest.
	read int
}

// NewScreen is a screen held in layout l.
func NewScreen(l surface.Layout) *Screen {
	return &Screen{layout: l, taps: make(chan image.Point), drags: make(chan surface.Drag),
		pens: make(chan surface.Pen, penQueue), hands: make(chan int), turns: make(chan struct{}),
		closed: make(chan struct{}), notify: make(chan struct{}, shownQueue)}
}

// Show records a frame.
func (s *Screen) Show(img *image.RGBA) error {
	l := surface.Portrait
	if img.Rect.Dx() > img.Rect.Dy() {
		l = surface.Landscape
	}
	s.mu.Lock()
	s.frames = append(s.frames, Shown{Kind: string(img.Pix), Layout: l})
	s.mu.Unlock()
	s.notify <- struct{}{}
	return s.ShowErr
}

// Layout is the way the screen is held.
func (s *Screen) Layout() surface.Layout {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.layout
}

// Hold sets the way the screen is held without a turn being reported: for a
// screen that starts held another way.
func (s *Screen) Hold(l surface.Layout) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.layout = l
}

// Turn is the tablet being turned to layout l, as AppLoad reports it. A run
// loop that never takes the turn fails the test.
func (s *Screen) Turn(t *testing.T, l surface.Layout) {
	t.Helper()
	s.Hold(l)
	select {
	case s.turns <- struct{}{}:
	case <-time.After(WaitLimit):
		t.Fatal("no wait loop took the turn")
	}
}

// Tap is a finger lifted at p; it waits until the app takes it.
func (s *Screen) Tap(p image.Point) { s.taps <- p }

// Drag is a finger moved across the screen; it waits until the app takes it.
func (s *Screen) Drag(d surface.Drag) { s.drags <- d }

// Drags are those made with Drag, however short.
func (s *Screen) Drags(int) <-chan surface.Drag { return s.drags }

// ShowPart records the part of a frame shown again.
func (s *Screen) ShowPart(_ *image.RGBA, part image.Rectangle) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.parts = append(s.parts, part)
	return s.ShowErr
}

// Parts are those shown again since it was last asked.
func (s *Screen) Parts() []image.Rectangle {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.parts
	s.parts = nil
	return out
}

// Quick and Write note what the app asked for; Writing says both were.
func (s *Screen) Quick(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quick = on
	return nil
}

// Refresh counts the full refreshes asked for; Refreshes is how many were.
func (s *Screen) Refresh() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleans++
	return nil
}

func (s *Screen) Refreshes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cleans
}

func (s *Screen) Write(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes = on
}

// Writing reports whether the pen writes and in the quick mode.
func (s *Screen) Writing() (writes, quick bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writes, s.quick
}

// Stroke is the pen drawn through places with nib.
func (s *Screen) Stroke(nib surface.Nib, through ...image.Point) {
	s.pens <- surface.Pen{Phase: surface.Down, At: through[0], Nib: nib}
	for _, p := range through[1:] {
		s.pens <- surface.Pen{Phase: surface.Moved, At: p, Nib: nib}
	}
	s.pens <- surface.Pen{Phase: surface.Up, At: through[len(through)-1], Nib: nib}
}

// Pen is one movement of the pen.
func (s *Screen) Pen(p surface.Pen) { s.pens <- p }

// Hand is n fingers tapping together; it waits until the app takes it.
func (s *Screen) Hand(n int) { s.hands <- n }

// Pens and Hands are what a run loop with a pen waits on.
func (s *Screen) Pens() <-chan surface.Pen { return s.pens }
func (s *Screen) Hands() <-chan int        { return s.hands }

// Close is the window closing.
func (s *Screen) Close() { close(s.closed) }

// Turns, Taps and Closed are what the run loop waits on.
func (s *Screen) Turns() <-chan struct{}   { return s.turns }
func (s *Screen) Taps() <-chan image.Point { return s.taps }
func (s *Screen) Closed() <-chan struct{}  { return s.closed }

// Wait is the next frame shown; none within WaitLimit fails the test.
func (s *Screen) Wait(t *testing.T) Shown {
	t.Helper()
	select {
	case <-s.notify:
	case <-time.After(WaitLimit):
		t.Fatal("no frame shown")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	got := s.frames[s.read]
	s.read++
	return got
}
