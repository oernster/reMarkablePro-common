package version

import (
	"errors"
	"testing"
)

func TestCompareGoesByTheNumbers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"1.1.1", "1.1.0", 1}, {"1.1.0", "1.1.1", -1}, {"1.10.0", "1.9.9", 1}, {"2.0.0", "1.9.9", 1},
		{"1.2", "1.2.0", 0}, {"1.2.0", "1.2", 0}, {"1.2.1", "1.2", 1}, {" 1.2.0\n", "1.2.0", 0},
	} {
		if got, err := Compare(c.a, c.b); err != nil || got != c.want {
			t.Errorf("%q against %q: %d %v, want %d", c.a, c.b, got, err, c.want)
		}
	}
}

func TestWhatIsNoVersionIsRefusedOnEitherSide(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{"", "1..0", "1.x", "1.-1.0", "v1.0.0"} {
		for _, pair := range [][2]string{{bad, "1.0.0"}, {"1.0.0", bad}} {
			if _, err := Compare(pair[0], pair[1]); !errors.Is(err, ErrNotOne) {
				t.Errorf("%q: %v", pair, err)
			}
		}
	}
}
