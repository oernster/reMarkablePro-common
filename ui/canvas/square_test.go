package canvas

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// A panel with square corners is drawn as the outline traced for one with
// round corners would be, wherever it is on the frame.
func TestASquarePanelIsTheTracedOne(t *testing.T) {
	t.Parallel()
	const width = 4
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	fill, edge := color.RGBA{0xff, 0xff, 0, 0xff}, color.RGBA{0, 0, 0xff, 0xff}
	for _, r := range []image.Rectangle{
		image.Rect(10, 10, 90, 60), image.Rect(-20, 30, 50, 120), image.Rect(5, 5, 11, 11),
	} {
		for _, in := range []color.Color{fill, nil} {
			square, traced := NewWhite(f, 100, 100), NewWhite(f, 100, 100)
			square.Panel(r, 0, width, in, edge)
			if in != nil {
				traced.Polygon(RoundRectPoints(r, 0), in)
			}
			inner := r.Inset(width)
			traced.Shape(edge, r, func(p Pen) {
				PolygonPath(p, RoundRectPoints(r, 0))
				if !inner.Empty() {
					PolygonPath(p, reversed(RoundRectPoints(inner, 0)))
				}
			})
			if !bytes.Equal(square.Img.Pix, traced.Img.Pix) {
				t.Errorf("%v filled %v is not the panel traced", r, in != nil)
			}
		}
	}
}

// A panel with round corners is the one traced whole, wherever it is on the frame.
func TestARoundPanelIsTheTracedOne(t *testing.T) {
	t.Parallel()
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	fill, edge := color.RGBA{0xff, 0xff, 0, 0xff}, color.RGBA{0, 0, 0xff, 0xff}
	for _, r := range []image.Rectangle{
		image.Rect(10, 10, 390, 260), image.Rect(-20, 30, 250, 420), image.Rect(200, -9, 431, 300), image.Rect(5, 5, 45, 45), image.Rect(5, 5, 300, 36),
	} {
		for _, rad := range []float64{3, 8, 14, 17.5, 30} {
			for _, width := range []float64{2, 3, 6, 10} {
				if 2*max(rad, width) > float64(min(r.Dx(), r.Dy())) {
					continue
				}
				for _, in := range []color.Color{fill, nil} {
					quick, traced := NewWhite(f, 400, 400), NewWhite(f, 400, 400)
					quick.Panel(r, rad, width, in, edge)
					traced.traced(r, r, rad, width, in, edge)
					if n := unlike(quick.Img, traced.Img); n > 0 {
						t.Errorf("%v, corner %v, line %v, filled %v: %d values differ", r, rad, width, in != nil, n)
					}
				}
			}
		}
	}
}

// unlike counts the values that differ by more than the one step of rounding that tracing a strip alone may make.
func unlike(a, b *image.RGBA) (n int) {
	for i := range a.Pix {
		if d := int(a.Pix[i]) - int(b.Pix[i]); d < -1 || d > 1 {
			n++
		}
	}
	return n
}

// A picture of the size asked for is copied pixel for pixel.
func TestAPictureOfItsOwnSizeIsCopied(t *testing.T) {
	t.Parallel()
	const side = 16
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(3, 5, 3+side, 5+side))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 7)
		if i%4 == 3 {
			img.Pix[i] = 0xff
		}
	}
	c := NewWhite(f, 40, 40)
	c.Picture(img, image.Rect(10, 12, 10+side, 12+side))
	for y := range side {
		for x := range side {
			if got, want := c.Img.RGBAAt(10+x, 12+y), img.RGBAAt(3+x, 5+y); got != want {
				t.Fatalf("(%d, %d) is %v, not %v", x, y, got, want)
			}
		}
	}
}
