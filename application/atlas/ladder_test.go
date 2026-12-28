package atlas

import "testing"

// A tap goes further for a larger setting and always comes to a whole number of steps.
func TestALadder(t *testing.T) {
	l := Ladder{{10, 1}, {100, 10}}
	for _, c := range []struct{ v, way, want int }{
		{0, 1, 1}, {9, 1, 10}, {10, 1, 20}, {10, -1, 9}, {20, -1, 10}, {25, 1, 30}, {25, -1, 20},
		{200, 1, 210}, {0, -1, -1}, {-9, -1, -10}, {-10, -1, -20}, {-20, 1, -10}, {-1, 1, 0},
	} {
		if got := l.After(c.v, c.way); got != c.want {
			t.Errorf("from %d, way %d, it is %d, not %d", c.v, c.way, got, c.want)
		}
	}
}
