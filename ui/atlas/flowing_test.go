package atlas_test

import (
	"image"
	"math"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// The lines of flow reach furthest in the middle of a channel, on the side it flows to; a liquid
// at rest has none.
func TestTheChannel(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	r := image.Rect(100, 100, 700, 300)
	// reach is how far to the left and to the right a stroke is found along a row.
	reach := func(s *atlas.Sheet, y int) (from, to int) {
		from, to = r.Max.X, r.Min.X
		for x := r.Min.X; x < r.Max.X; x++ {
			if s.Img.RGBAAt(x, y) == theme.Blue {
				from, to = min(from, x), max(to, x)
			}
		}
		return from, to
	}
	mid, near := (r.Min.Y+r.Max.Y)/2, r.Min.Y+40
	for _, way := range []int{-1, 0, 1} {
		s := atlas.New(atlas.For(surface.Landscape), fonts, screens.About{}, atlas.Firsts{}).Blank()
		s.Channel(r, atlas.Flowing{Lines: 5, Way: way, Liquid: theme.Cyan, Strokes: theme.Blue})
		if s.Img.RGBAAt(r.Min.X+20, mid) != theme.Cyan || s.Img.RGBAAt(r.Min.X+20, r.Min.Y+8) != theme.Grey {
			t.Error("the liquid is not between its walls")
		}
		from, to := reach(s, mid)
		slowFrom, slowTo := reach(s, near)
		switch {
		case way == 0 && to > from:
			t.Error("a liquid at rest flows")
		case way > 0 && to <= slowTo:
			t.Errorf("it is no faster in the middle: %d and %d", to, slowTo)
		case way < 0 && from >= slowFrom:
			t.Errorf("it is no faster in the middle to the left: %d and %d", from, slowFrom)
		}
	}
}

// A part of a circle starts at its first angle and ends at its last, clockwise on the page.
func TestAnArc(t *testing.T) {
	t.Parallel()
	const near = 1e-9
	of := atlas.Arc(10, 20, 5, 0, 90)
	first, last := of[0], of[len(of)-1]
	if math.Abs(first[0]-15) > near || math.Abs(first[1]-20) > near || math.Abs(last[0]-10) > near || math.Abs(last[1]-25) > near {
		t.Errorf("it goes from %v to %v", first, last)
	}
}
