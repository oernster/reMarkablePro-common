package outlines

import "testing"

// The line from a name ends on its part: where it is asked for when that is on the part,
// else at the nearest edge, that of a hole among them.
func TestAPlaceOnAPart(t *testing.T) {
	t.Parallel()
	ring := Part{Name: "ring", Shapes: []Shape{square(0, 0, []Point{{2, 2}, {8, 2}, {8, 8}, {2, 8}})}}
	for what, c := range map[string]struct{ to, want Point }{
		"on it": {Point{1, 5}, Point{1, 5}}, "beside it": {Point{-4, 5}, Point{0, 5}}, "past a corner": {Point{12, 13}, Point{10, 10}}, "in its hole": {Point{5, 7}, Point{5, 8}},
	} {
		if got := ring.Nearest(c.to); got != c.want {
			t.Errorf("%s: %v, not %v", what, got, c.want)
		}
	}
	s := Stage{Parts: []Part{ring}}
	if s.Of("ring") == nil || s.Of("pin") != nil {
		t.Error("the wrong part is found")
	}
}
