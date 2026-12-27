package outlines

import (
	"math"
	"testing"
)

// square is a shape 10 wide with its left top corner at x, y.
func square(x, y float64, holes ...[]Point) Shape {
	return Shape{Outline: []Point{{x, y}, {x + 10, y}, {x + 10, y + 10}, {x, y + 10}}, Holes: holes}
}

// Two parts of a plane that lie over each other are found with how deep; what lies behind, is
// of one body or stands in a hole does not clash.
func TestClash(t *testing.T) {
	t.Parallel()
	one := Part{Name: "wheel", Body: "wheel", Shapes: []Shape{square(0, 0)}}
	ring := Part{Name: "ring", Body: "ring", Shapes: []Shape{square(0, 0, []Point{{1, 1}, {9, 1}, {9, 9}, {1, 9}})}}
	small := func(plane, body string) Part {
		return Part{Name: "pin", Body: body, Plane: plane, Shapes: []Shape{{Outline: []Point{{4, 4}, {6, 4}, {6, 4}, {5, 7}}}}}
	}
	for what, c := range map[string]struct {
		parts []Part
		deep  float64
	}{
		"over":     {[]Part{one, small("", "pin")}, 4},
		"behind":   {[]Part{one, small("front", "pin")}, 0},
		"one body": {[]Part{one, small("", "wheel")}, 0},
		"a hole":   {[]Part{ring, small("", "pin")}, 0},
	} {
		if deep, _, _ := (Stage{Parts: c.parts}).Clash(); math.Abs(deep-c.deep) > 1e-9 {
			t.Errorf("%s: %v deep", what, deep)
		}
	}
	on := Part{Name: "pin", Body: "pin", Shapes: []Shape{{Outline: []Point{{0.5, 5}, {-3, 5}, {-3, 6}}}}}
	if deep, a, b := (Stage{Parts: []Part{ring, on}}).Clash(); deep != 0.5 || a != "pin" || b != "ring" {
		t.Errorf("%s lies %v deep in %s", a, deep, b)
	}
}
