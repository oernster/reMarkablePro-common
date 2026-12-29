package rating

import "testing"

func TestWhatAGameChanges(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		first, second int
		score         float64
		after, other  int
	}{
		{1200, 1200, Win, 1216, 1184},
		{1200, 1400, Win, 1224, 1376},
		{1200, 1400, Loss, 1192, 1408},
		{1200, 1200, Draw, 1200, 1200},
		{1400, 1200, Draw, 1392, 1208},
	} {
		if a, b := After(c.first, c.second, c.score); a != c.after || b != c.other {
			t.Errorf("%d and %d at %g come to %d and %d, want %d and %d", c.first, c.second, c.score, a, b, c.after, c.other)
		}
	}
}
