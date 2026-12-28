package testkit

import (
	"image"
	"sync"
	"testing"

	"remarkablepro-common/ui/spots"
)

// Places are those the last frame drawn answers taps in, kept by a test's
// painter beside the loop that draws.
type Places[A comparable] struct {
	mu  sync.Mutex
	now []spots.Spot[A]
}

// Set notes the places of a frame.
func (p *Places[A]) Set(of []spots.Spot[A]) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now = of
}

// First is what the first place that asks for act is of, if there is one.
func (p *Places[A]) First(act A) (at int, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.now {
		if s.Act == act {
			return s.At, true
		}
	}
	return 0, false
}

// Last is what the last place that asks for act is of, if there is one.
func (p *Places[A]) Last(act A) (at int, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.now {
		if s.Act == act {
			at, ok = s.At, true
		}
	}
	return at, ok
}

// Has is the place that asks for act at at, if the frame has one.
func (p *Places[A]) Has(act A, at int) (image.Rectangle, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.now {
		if s.Act == act && s.At == at {
			return s.Box, true
		}
	}
	return image.Rectangle{}, false
}

// Find is Has, failing the test when there is none.
func (p *Places[A]) Find(t *testing.T, act A, at int) image.Rectangle {
	t.Helper()
	box, ok := p.Has(act, at)
	if !ok {
		t.Fatalf("nothing showing does %v at %d", act, at)
	}
	return box
}
