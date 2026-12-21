package screens

import (
	"image"
	"testing"
)

// A tap within MenuMargin of the menu control's drawing is on it; one
// further out is not.
func TestTheMenuControlIsHitWithinItsMargin(t *testing.T) {
	t.Parallel()
	r := image.Rect(100, 100, 196, 176)
	cases := map[image.Point]bool{
		{148, 138}:                      true,
		{r.Min.X - MenuMargin, r.Min.Y}: true,
		{r.Max.X + MenuMargin - 1, 138}: true,
		{r.Min.X - MenuMargin - 1, 138}: false,
		{148, r.Max.Y + MenuMargin}:     false,
	}
	for p, want := range cases {
		if got := MenuHit(r, p); got != want {
			t.Errorf("tap at %v: hit %v, want %v", p, got, want)
		}
	}
}
