package theme

import (
	"image/color"
	"testing"
)

// A country is filled by the step its number stands on; one with nothing stays white.
func TestTints(t *testing.T) {
	t.Parallel()
	of := Tints{{Least: 1, Col: Yellow, Words: "1"}, {Least: 2, Col: Red, Words: "2 or more"}, {Col: White, Words: "none"}}
	for n, want := range map[int]color.RGBA{0: White, 1: Yellow, 2: Red, 50: Red} {
		if got := of.Counted(n); got != want {
			t.Errorf("%d is %v, not %v", n, got, want)
		}
	}
}
