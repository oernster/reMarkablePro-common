package screens

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

func sheet(t *testing.T) canvas.Canvas {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return canvas.NewWhite(fonts, 400, 300)
}

func TestLinesStopAtTheLastBaseline(t *testing.T) {
	t.Parallel()
	c := sheet(t)
	const words = "some words that take several lines of this small sheet"
	if y := Lines(c, words, 0, 60, 50, 300, 160, 40, canvas.Sans); y != 210 {
		t.Errorf("the next line would be at %d, want 210", y)
	}
	if y := Lines(c, words, 0, 200, 50, 300, 160, 40, canvas.Sans); y != 200 {
		t.Error("a line was drawn below the last")
	}
	if y := Lines(c, "", 0, 60, 50, 300, 160, 40, canvas.Sans); y != 60 {
		t.Error("no words took a line")
	}
	got := Wrapped(c, words, 300, 2, 40, canvas.Sans)
	if len(got) != 2 || !strings.HasSuffix(got[1], "…") {
		t.Errorf("wrapped to %q", got)
	}
}

// An arrow points its way in the ink of a button that leads somewhere, grey
// when it does not.
func TestAnArrow(t *testing.T) {
	t.Parallel()
	c := sheet(t)
	Arrow(c, image.Rect(0, 0, 104, 104), 1, true)
	Arrow(c, image.Rect(200, 0, 304, 104), -1, false)
	for at, want := range map[image.Point]any{
		{X: 76, Y: 52}: theme.Black, {X: 26, Y: 52}: theme.White, {X: 228, Y: 52}: theme.Idle, {X: 278, Y: 52}: theme.White,
	} {
		if got := c.Img.RGBAAt(at.X, at.Y); got != want {
			t.Errorf("at %v: %v, want %v", at, got, want)
		}
	}
}

func TestTheSignsOfTheFoot(t *testing.T) {
	t.Parallel()
	c := sheet(t)
	middle := func(x int) canvas.Canvas { return c.Centred(image.Rect(x, 0, x+100, 100), 100) }
	HouseSign(middle(0), 5, true)
	HouseSign(middle(100), 5, false)
	GlassSign(middle(200), 5)
	if c.Img.RGBAAt(50, 44) != theme.Black || c.Img.RGBAAt(150, 44) != theme.White {
		t.Error("only the page showing has its house filled")
	}
	if c.Img.RGBAAt(270, 70) != theme.Black || c.Img.RGBAAt(245, 45) != theme.White {
		t.Error("the glass has no handle or is not clear")
	}
}
