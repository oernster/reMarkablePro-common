package ink

import "testing"

// A list shows the first line of what is written by hand.
func TestFirstLine(t *testing.T) {
	t.Parallel()
	drawn := func(at ...float64) (s Stroke) {
		for i := 0; i < len(at); i += 2 {
			s.Points = append(s.Points, Point{X: at[i], Y: at[i+1], W: 2})
		}
		return s
	}
	letter := func(x, y float64) Stroke { return drawn(x, y, x+10, y+20) }
	word := []Stroke{letter(0, 0), letter(20, 0), letter(40, 0), letter(60, 0)}
	for name, of := range map[string]struct {
		more []Stroke
		want int
	}{
		"one line":                      {nil, 4},
		"a dot put on the first letter": {[]Stroke{drawn(5, -8)}, 5},
		"a bar through the second":      {[]Stroke{drawn(18, 5, 32, 5)}, 5},
		"a tail under the last":         {[]Stroke{drawn(72, 12, 68, 32)}, 5},
		"a second line":                 {[]Stroke{letter(0, 30), letter(20, 30)}, 4},
		"a second line close under":     {[]Stroke{letter(0, 16)}, 4},
	} {
		if got := FirstLine(append(word[:4:4], of.more...)); len(got) != of.want {
			t.Errorf("%s: %d strokes, not %d", name, len(got), of.want)
		}
	}
	if FirstLine(nil) != nil {
		t.Error("no strokes have a line")
	}
}
