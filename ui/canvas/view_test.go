package canvas

import (
	"image"
	"image/color"
	"testing"
)

// The view the tests draw through: half size, from (100, 40).
const viewScale = 0.5

var viewOrigin = image.Pt(100, 40)

// inked is the box around every pixel of img that is not white.
func inked(img *image.RGBA) image.Rectangle {
	white := color.RGBAModel.Convert(color.White)
	var box image.Rectangle
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.At(x, y) != white {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// TestWithinPlacesShapesAtItsScale fills a rectangle and paints pixel by
// pixel through a half-size view: each lands at the origin plus half its
// place and half its size.
func TestWithinPlacesShapesAtItsScale(t *testing.T) {
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	want := image.Rect(150, 90, 250, 140)
	c := NewWhite(f, 400, 300)
	c.Within(viewScale, viewOrigin).Fill(image.Rect(100, 100, 300, 200), color.Black)
	if got := inked(c.Img); got != want {
		t.Errorf("filled %v, want %v", got, want)
	}
	c = NewWhite(f, 400, 300)
	c.Within(viewScale, viewOrigin).Paint(image.Rect(100, 100, 300, 200), func(x, y float64) (color.RGBA, bool) {
		return color.RGBA{A: 0xff}, true
	})
	if got := inked(c.Img); got != want {
		t.Errorf("painted %v, want %v", got, want)
	}
}

// TestWithinSetsTextAtItsScale draws a word through a half-size view: its
// ink starts at half its x from the origin and is about half as wide, while
// TextWidth answers in the drawing's own units.
func TestWithinSetsTextAtItsScale(t *testing.T) {
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const word, size, x, y = "Extreme", 52, 300, 200
	full := New(f, 1, 1).TextWidth(word, size, true)
	c := NewWhite(f, 600, 400)
	v := c.Within(viewScale, viewOrigin)
	end := v.Text(word, x, y, size, true, color.Black, Start)
	ink := inked(c.Img)
	if left := viewOrigin.X + x/2; ink.Min.X < left-1 || ink.Min.X > left+size/4 {
		t.Errorf("ink starts at %d, want about %d", ink.Min.X, left)
	}
	if half := full / 2; ink.Dx() > half+size/4 || ink.Dx() < half-size/4 {
		t.Errorf("ink is %d wide, want about %d", ink.Dx(), half)
	}
	if w := v.TextWidth(word, size, true); w < full-size/4 || w > full+size/4 {
		t.Errorf("TextWidth through the view is %d, want about %d", w, full)
	}
	if end < x+full-size/4 || end > x+full+size/4 {
		t.Errorf("Text ends at %d in the drawing's units, want about %d", end, x+full)
	}
}
