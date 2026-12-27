package atlas

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// An arrow has its head at its last point, whichever way its line bends and however short it is,
// with a black edge that shows it on white; a number stands in a white disc.
func TestAWayAndANumber(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	p := New(For(surface.Landscape), fonts, screens.About{}, Firsts{})
	for what, c := range map[string]struct {
		line       [][2]float64
		head, tail image.Point
	}{
		"straight":            {[][2]float64{{100, 300}, {100, 100}}, image.Pt(100, 120), image.Pt(100, 250)},
		"round a corner":      {[][2]float64{{100, 300}, {100, 200}, {290, 200}, {300, 200}}, image.Pt(280, 200), image.Pt(100, 250)},
		"shorter than a head": {[][2]float64{{100, 120}, {100, 100}}, image.Pt(100, 115), image.Pt(100, 121)},
	} {
		s := p.Blank()
		s.Way(c.line, Way{Thick: 10, Head: 30, Fill: theme.Green})
		at := c.line[len(c.line)-1]
		if got := s.Img.RGBAAt(c.head.X, c.head.Y); got != theme.Green {
			t.Errorf("%s: its head is %v", what, got)
		}
		if got := s.Img.RGBAAt(c.tail.X, c.tail.Y); got != theme.Green {
			t.Errorf("%s: its line is %v", what, got)
		}
		if got := s.Img.RGBAAt(int(at[0]), int(at[1])); got == theme.White {
			t.Errorf("%s: nothing stands at its end", what)
		}
	}
	s := p.Blank()
	for i, n := range []int{8, 12} {
		at := image.Pt(100+100*i, 100)
		s.Numbered(at, n)
		if s.Img.RGBAAt(at.X-NumberReach+2, at.Y) != theme.Black || s.Img.RGBAAt(at.X, at.Y-NumberReach+7) != theme.White {
			t.Errorf("%d stands in no disc", n)
		}
	}
}
