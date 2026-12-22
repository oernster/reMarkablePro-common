package screens

import (
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// A button is black on white; one that is on is white on black.
func TestButtons(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const width, height, inside = 300, 88, 10
	c := canvas.NewWhite(fonts, width, height)
	Button(c, c.Img.Bounds(), "Go", StoryPx)
	if c.Img.RGBAAt(1, 1) != theme.Black || c.Img.RGBAAt(inside, inside) != theme.White {
		t.Error("a button is not a black edge round white")
	}
	ButtonOn(c, c.Img.Bounds(), "Go", StoryPx)
	if c.Img.RGBAAt(inside, inside) != theme.Black {
		t.Error("a button that is on is not black")
	}
}
