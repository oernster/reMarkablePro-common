package theme

import (
	"image/color"
	"testing"

	"remarkablepro-common/domain/ink"
)

// Every hue a pen has is a colour of its own.
func TestEveryHueIsItsOwn(t *testing.T) {
	t.Parallel()
	inks := map[color.RGBA]bool{}
	for h := range ink.Hues {
		inks[Ink(h)] = true
	}
	if len(inks) != int(ink.Hues) {
		t.Errorf("%d hues are written in %d colours", ink.Hues, len(inks))
	}
}
