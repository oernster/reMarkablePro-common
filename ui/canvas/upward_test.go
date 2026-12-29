package canvas

import (
	"image"
	"image/color"
	"testing"
)

// inked is the box of what is not white.
func inkedBox(c Canvas) (out image.Rectangle) {
	b := c.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c.Img.RGBAAt(x, y) != (color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return out
}

// Words that stand take as much room up as they take along when they lie, to the left of their baseline and over
// their foot; what reaches out of the picture is left out.
func TestWordsThatStand(t *testing.T) {
	t.Parallel()
	fonts, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const side, at, px = 400, 300, 36
	lying, standing := NewWhite(fonts, side, side), NewWhite(fonts, side, side)
	lying.StyledText("Berbere", 0, at, px, styleOf(false), color.Black, Start)
	standing.Upward("Berbere", at, at, px, styleOf(false), color.Black)
	a, b := inkedBox(lying), inkedBox(standing)
	if a.Dx() != b.Dy() || a.Dy() != b.Dx() {
		t.Errorf("lying %v, standing %v", a, b)
	}
	if b.Max.Y > at+1 || b.Max.X > at+1 {
		t.Errorf("standing from %d, %d it is at %v", at, at, b)
	}
	standing.Upward("Berbere", 0, 0, px, styleOf(false), color.Black)
}
