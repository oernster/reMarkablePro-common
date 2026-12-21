package canvas

import (
	"image/color"
	"testing"
)

// counts tallies img's pixels that are not white: those exactly col, then
// all of them.
func counts(c Canvas, col color.Color) (exact, ink int) {
	white := color.RGBAModel.Convert(color.White)
	want := color.RGBAModel.Convert(col)
	b := c.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			switch p := c.Img.At(x, y); {
			case p == want:
				exact++
				ink++
			case p != white:
				ink++
			}
		}
	}
	return exact, ink
}

// TestSolidTextHasNoBlendedEdge draws a key in a colour both ways, plain and
// through a half-size view: StyledText leaves blended pixels at its edges,
// SolidText none, every pixel it draws being exactly the colour; both end
// at the same x.
func TestSolidTextHasNoBlendedEdge(t *testing.T) {
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const word, size, x, y = "line: temperature", 30, 20, 60
	purple := color.RGBA{0x80, 0x00, 0xff, 0xff}
	for name, view := range map[string]func(Canvas) Canvas{
		"plain": func(c Canvas) Canvas { return c },
		"view":  func(c Canvas) Canvas { return c.Within(viewScale, viewOrigin) },
	} {
		blended := NewWhite(f, 600, 200)
		wantEnd := view(blended).StyledText(word, x, y, size, styleOf(true), purple, Start)
		if exact, ink := counts(blended, purple); exact == ink {
			t.Errorf("%s: StyledText left no blended pixel, so the comparison proves nothing", name)
		}
		solid := NewWhite(f, 600, 200)
		end := view(solid).SolidText(word, x, y, size, styleOf(true), purple, Start)
		if exact, ink := counts(solid, purple); ink == 0 || exact != ink {
			t.Errorf("%s: SolidText drew %d pixels, %d of them exactly the colour", name, ink, exact)
		}
		if end != wantEnd {
			t.Errorf("%s: SolidText ends at %d, StyledText at %d", name, end, wantEnd)
		}
	}
}

// TestSolidTextStopsAtTheImageEdge draws past the right edge: what is
// inside is drawn, nothing panics.
func TestSolidTextStopsAtTheImageEdge(t *testing.T) {
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	c := NewWhite(f, 60, 60)
	c.SolidText("100%", 40, 40, 30, styleOf(false), color.Black, Start)
	if _, ink := counts(c, color.Black); ink == 0 {
		t.Error("nothing drawn inside the image")
	}
}
