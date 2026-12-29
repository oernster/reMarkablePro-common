package compendium_test

import (
	"math"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

func near(a, b [2]float64) bool { return math.Hypot(a[0]-b[0], a[1]-b[1]) < 1e-9 }

// A curve begins and ends where it is told to and bends between; points that are no curve stay as they are.
func TestACurveGoesFromEndToEnd(t *testing.T) {
	t.Parallel()
	got := compendium.Curve([][2]float64{{0, 0}, {0, 10}, {10, 10}, {10, 0}}, [][2]float64{{20, 0}})
	last := len(got) - 1
	if !near(got[0], [2]float64{0, 0}) || !near(got[last-1], [2]float64{10, 0}) || !near(got[last], [2]float64{20, 0}) {
		t.Errorf("it goes from %v by %v to %v", got[0], got[last-1], got[last])
	}
	if middle := got[(last-1)/2]; !near(middle, [2]float64{5, 7.5}) {
		t.Errorf("its middle is %v", middle)
	}
}

// Half an oval goes from its right end round its foot to its left one.
func TestAnOvalGoesRound(t *testing.T) {
	t.Parallel()
	got := compendium.Oval(100, 50, 30, 10, 0, 180)
	if !near(got[0], [2]float64{130, 50}) || !near(got[len(got)/2], [2]float64{100, 60}) || !near(got[len(got)-1], [2]float64{70, 50}) {
		t.Errorf("it goes from %v by %v to %v", got[0], got[len(got)/2], got[len(got)-1])
	}
}

// An arrow's head points at the last place; one that goes nowhere is not drawn. A pipe is its hue within black.
func TestAnArrowAndAPipe(t *testing.T) {
	t.Parallel()
	got := compendium.Arrow([][2]float64{{0, 0}, {100, 0}}, 10)
	if len(got) != 2 || !near(got[1].(leaves.Poly).At[0], [2]float64{100, 0}) || got[0].(leaves.Poly).At[1][0] >= 100 {
		t.Errorf("the arrow is %+v", got)
	}
	if got := compendium.Arrow([][2]float64{{5, 5}, {5, 5}}, 10); got != nil {
		t.Errorf("an arrow to where it is: %+v", got)
	}
	pipe := compendium.Pipe([][2]float64{{0, 0}, {9, 9}}, leaves.Green, 8)
	if in, out := pipe[1].(leaves.Poly), pipe[0].(leaves.Poly); in.Ink != leaves.Green || out.Ink != "" || out.Edge <= in.Edge {
		t.Errorf("the pipe is %+v", pipe)
	}
}

// Bars are as long as their values on one scale; one may have a fill and a tap of its own.
func TestBarsAreOnOneScale(t *testing.T) {
	t.Parallel()
	own := leaves.Fill{Hue: leaves.Red}
	act := leaves.Reset("a")
	d := compendium.Bars{Left: 100, Right: 100, Top: 50, Fill: leaves.Fill{Hue: leaves.Yellow}, Low: 60, Most: 90}.Of([]compendium.Lying{{Name: "a", Said: "50", Value: 50}, {Name: "b", Said: "10", Value: 10, Fill: &own, Act: act}})
	if d.Low != 120 || d.Most != 180 {
		t.Errorf("two rows are from %d to %d high", d.Low, d.Most)
	}
	var boxes []leaves.Poly
	taps := 0
	for _, m := range d.What(leaves.Room{W: 700, H: 160}) {
		switch m := m.(type) {
		case leaves.Poly:
			boxes = append(boxes, m)
		case leaves.Tap:
			taps++
		}
	}
	long := func(p leaves.Poly) float64 { return p.At[1][0] - p.At[0][0] }
	if len(boxes) != 2 || long(boxes[0]) != 500 || long(boxes[1]) != 100 || boxes[0].Fill.Hue != leaves.Yellow || boxes[1].Fill.Hue != leaves.Red || taps != 1 {
		t.Errorf("the bars are %+v with %d taps", boxes, taps)
	}
}
