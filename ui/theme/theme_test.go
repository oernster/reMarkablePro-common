package theme

import (
	"image/color"
	"math"
	"testing"
)

func TestContrastMatchesWCAG(t *testing.T) {
	t.Parallel()
	if got := Contrast(Black, White); math.Abs(got-21) > 0.01 {
		t.Errorf("black on white is %.2f, want 21", got)
	}
	if got := Contrast(Red, Red); got != 1 {
		t.Errorf("a colour on itself is %.2f, want 1", got)
	}
}

// Text on each pure hue is whichever of black and white contrasts more:
// white on blue and purple, black on the rest.
func TestTextOnAHueIsTheOneThatReadsBest(t *testing.T) {
	t.Parallel()
	for hue, want := range map[color.RGBA]color.RGBA{Red: Black, Orange: Black, Yellow: Black, Green: Black, Cyan: Black, Blue: White, Purple: White} {
		if got := On(hue); got != want {
			t.Errorf("on %v: %v, want %v", hue, got, want)
		}
	}
}

// A line round a box shows against it, a black one's too.
func TestAnEdgeShows(t *testing.T) {
	t.Parallel()
	if Edge(Black) == Black || Edge(White) != Black {
		t.Error("an edge does not show")
	}
}
