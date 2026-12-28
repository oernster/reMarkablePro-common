package loop_test

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/writing"
)

// traced are the boxes of a page that measures what is written in them.
type traced struct{ jotted }

func (t traced) Reads(on bool)                   { t.of.reads = on }
func (t traced) Takes(_ int, n surface.Nib) bool { return !t.of.refusing && !n.Rubber }
func (t traced) Wrote(_ int, n surface.Nib)      { t.of.wrote = append(t.of.wrote, n) }

var _ writing.Traced = traced{}

// A page that measures is told of each stroke with the pen as it was put down, says what it
// found only once the pen has been away and is read on no other page.
func TestAPageThatMeasures(t *testing.T) {
	t.Parallel()
	r, at, w, cancel := jotting(t, true, func(j *jotters) { j.measures = true })
	frames := r.Screen.Frames()
	for touch := 1; touch <= 2; touch++ {
		nib := surface.Nib{Pressure: 1, Touch: touch}
		r.moves(1, nib, surface.Down, 100)
		nib.Touch++ // the next has begun by the time the lift is told of
		r.moves(1, nib, surface.Moved, 200)
		r.moves(1, nib, surface.Up, 200)
	}
	r.moves(1, surface.Nib{Rubber: true}, surface.Down, 100)
	r.moves(1, surface.Nib{Rubber: true}, surface.Up, 100)
	r.Screen.Hand(1)
	if n := r.Screen.Frames(); n != frames {
		t.Errorf("%d pages were drawn while it was written on", n-frames)
	}
	ends(t, w.quiet)
	r.Sees("ink 0 and 2", "failed true")
	r.Does(atlas.Menu, 0)
	r.Sees("menu")
	cancel()
	testkit.Stopped(t, r.Done)
	if got := []int{at.wrote[0].Touch, at.wrote[1].Touch}; len(at.wrote) != 2 || !slices.Equal(got, []int{1, 2}) {
		t.Errorf("it was told of %v", at.wrote)
	}
	if at.saves != 1 {
		t.Errorf("it was asked %d times", at.saves)
	}
}

// Such a page is no longer told of the pen once another shows; where it takes no ink the pen does
// nothing in its box.
func TestAPageThatMeasuresIsLeft(t *testing.T) {
	t.Parallel()
	r, at, _, cancel := jotting(t, false, func(j *jotters) { j.measures, j.refusing = true, true })
	r.line(1, surface.Plain)
	r.again("ink 0 and 0")
	r.Does(atlas.Open, 0)
	r.Sees("planet 0")
	cancel()
	testkit.Stopped(t, r.Done)
	if at.reads || len(at.wrote) > 0 {
		t.Errorf("it is still read: %v, told of %v", at.reads, at.wrote)
	}
}
