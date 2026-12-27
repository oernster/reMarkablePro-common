package atlas

import "testing"

// A result has at most five digits, a half rounded up once from all of them; a very small or
// large one has a power of ten.
func TestAResult(t *testing.T) {
	t.Parallel()
	for v, want := range map[float64]string{
		0: "0", 2: "2", .01227184630: "0.012272", 3.90625: "3.9063", 13.5335283: "13.534", -40: "−40", 1234567: "1234600", 12345678: "1.2346 × 10⁷",
		2e-5: "2 × 10⁻⁵", 1e-4: "0.0001", 8.14873309e10: "8.1487 × 10¹⁰", 9.99996: "10", 2.88455: "2.8846",
	} {
		if got := Result(v); got != want {
			t.Errorf("%g is written %q, not %q", v, got, want)
		}
	}
}

// A scale has a mark at each of its steps, with its unit and no comma.
func TestAScale(t *testing.T) {
	t.Parallel()
	s := ScaleOf(0, 2000, 4, "°")
	if len(s.Marks) != 5 || s.Marks[1] != (Mark{500, "500°"}) || s.Marks[4] != (Mark{2000, "2000°"}) || s.To != 2000 {
		t.Errorf("the scale is %+v", s)
	}
}

// A scale ends on the first round value that has room for what it is to reach.
func TestWhereAScaleEnds(t *testing.T) {
	t.Parallel()
	for most, want := range map[float64]float64{0: 1, -3: 1, 2: 2, 2.1: 4, 8: 8, 600: 800, .19635: .2, 9: 10, 21: 40, 39: 40, 41: 80, .0009: .001} {
		if got := Reaching(most, 4); got < want*(1-1e-12) || got > want*(1+1e-12) {
			t.Errorf("to reach %g the scale ends at %g, not %g", most, got, want)
		}
	}
	if got := Reaching(35, 4); got != 40 {
		t.Errorf("to reach 35 it ends at %g", got)
	}
}
