package canvas

import (
	"image"
	"image/color"
	"sync/atomic"
	"testing"

	"remarkablepro-common/ui/theme"
)

// Every piece of work is done once; one that panics is the caller's to say.
func TestTogether(t *testing.T) {
	t.Parallel()
	const pieces = 37
	var done [pieces]atomic.Int32
	Together(pieces, func(i int) { done[i].Add(1) })
	for i := range done {
		if n := done[i].Load(); n != 1 {
			t.Errorf("piece %d was done %d times", i, n)
		}
	}
	Together(0, func(int) { t.Error("work was made up") })
	defer func() {
		if p := recover(); p != "broken" {
			t.Errorf("the panic came back as %v", p)
		}
	}()
	Together(pieces, func(i int) {
		if i == pieces-1 {
			panic("broken")
		}
	})
}

func TestTheStripsCoverTheBox(t *testing.T) {
	t.Parallel()
	const many = 7 // which does not divide the height
	box := image.Rect(3, 5, 90, 93)
	y := box.Min.Y
	for _, s := range Strips(box, many) {
		if s.Min.Y != y || s.Min.X != box.Min.X || s.Dx() != box.Dx() {
			t.Errorf("a strip covers %v", s)
		}
		y = s.Max.Y
	}
	if y != box.Max.Y {
		t.Errorf("the strips end at %d", y)
	}
}

// What is drawn in strips is what is drawn at once, to a few steps of colour out
// of 255: the sums behind a soft edge are rounded from the top of a strip.
// Nothing outside the box is touched, whatever scale the canvas draws at.
func TestSharedDrawsTheSame(t *testing.T) {
	t.Parallel()
	const side, steps = 240, 4
	box := image.Rect(10, 10, 230, 200)
	shapes := func(c Canvas) {
		c.Polygon([][2]float64{{-20, 30.3}, {200.5, 12.7}, {150.2, 250}, {31, 180.4}}, theme.Green)
		c.Line(12, 14, 220, 190, 2.5, theme.Black)
		c.Disc(120, 100, 41.5, theme.Blue)
		c.Fill(image.Rect(60, 0, 80, side), theme.Red)
	}
	for name, view := range map[string]func(Canvas) Canvas{
		"as it is": func(c Canvas) Canvas { return c },
		"scaled":   func(c Canvas) Canvas { return c.Within(0.5, image.Pt(7, 9)) },
	} {
		one, many := view(New(nil, side, side)), view(New(nil, side, side))
		inside := one.v.rect(box)
		part := one
		part.Img = one.Img.SubImage(inside).(*image.RGBA)
		shapes(part)
		many.Shared(box, shapes)
		painted := 0
		for y := range side {
			for x := range side {
				a, b := one.Img.RGBAAt(x, y), many.Img.RGBAAt(x, y)
				if !alike(a, b, steps) {
					t.Fatalf("%s: (%d, %d) is %v at once and %v in strips", name, x, y, a, b)
				}
				if b != (color.RGBA{}) {
					painted++
				}
			}
		}
		if painted == 0 {
			t.Errorf("%s: nothing was drawn", name)
		}
	}
}

func alike(a, b color.RGBA, steps int) bool {
	for _, d := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B), int(a.A) - int(b.A)} {
		if d > steps || d < -steps {
			return false
		}
	}
	return true
}
