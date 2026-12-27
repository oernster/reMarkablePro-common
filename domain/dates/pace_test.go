package dates

import (
	"math"
	"testing"
)

// A year stands along its own part of the line; the ends move on by whole steps for one past them.
func TestThePace(t *testing.T) {
	t.Parallel()
	p := Pace{{-1000, 1000, 500, 40}, {1000, 2000, 100, 60}}
	for year, want := range map[int]float64{-1000: 0, 0: 0.2, 1000: 0.4, 1500: 0.7, 2000: 1, 2100: 1} {
		if got := p.At(year); math.Abs(got-want) > 1e-12 {
			t.Errorf("%d stands at %v, not %v", year, got, want)
		}
	}
	far := p.Holding([]int{-1501, 1200, 2001})
	if far[0].From != -2000 || far[1].To != 2100 {
		t.Errorf("the line goes from %d to %d", far[0].From, far[1].To)
	}
	if p[0].From != -1000 || p[1].To != 2000 {
		t.Error("the line it was made from has changed")
	}
	if Pace(nil).Holding([]int{1}) != nil {
		t.Error("a line of no parts holds a year")
	}
}
