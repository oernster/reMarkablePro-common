package plot

import (
	"image"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// field is an extent of ten degrees drawn ten pixels a degree.
var field = geography.Extent{West: 0, South: 0, East: 10, North: 10, Squeeze: 1, MostZoom: 3}

func plain(t *testing.T, w, h int) canvas.Canvas {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return canvas.NewWhite(fonts, w, h)
}

// A ring in view keeps the corners that show; one out of view is left out.
func TestRingsAreTraced(t *testing.T) {
	t.Parallel()
	const u = geography.UnitsPerDegree
	rings := geography.Rings{
		geography.NewRing([]geography.Point{{X: u, Y: u}, {X: u + 1, Y: u}, {X: 5 * u, Y: u}, {X: 5 * u, Y: 5 * u}}),
		geography.NewRing([]geography.Point{{X: 90 * u, Y: u}, {X: 91 * u, Y: u}, {X: 91 * u, Y: 2 * u}}),
	}
	got := Trace(rings, []int{0, 1}, field.On(field.Whole(), side, side), image.Pt(7, 3))
	want := Line{{17, 93}, {57, 93}, {57, 53}}
	if len(got) != 1 || len(got[0]) != len(want) {
		t.Fatalf("traced %v", got)
	}
	for i, d := range got[0] {
		if !d.Near(want[i], 0.01) {
			t.Errorf("corner %d is at %v, want %v", i, d, want[i])
		}
	}
}

// A mark stands where its place is; one that would be cut is left off.
func TestAMark(t *testing.T) {
	t.Parallel()
	c := plain(t, side, side)
	f := field.On(field.Whole(), side, side)
	Mark(c, geography.Place{Lon: 1, Lat: 5}, f, c.Img.Rect)
	if n := count(c.Img, theme.White); n != side*side {
		t.Errorf("a cut mark left %d pixels", side*side-n)
	}
	Mark(c, geography.Place{Lon: 5, Lat: 5}, f, c.Img.Rect)
	if c.Img.RGBAAt(50, 50) != theme.Black || c.Img.RGBAAt(50, 60) != theme.White || c.Img.RGBAAt(50, 70) != theme.Black {
		t.Error("the mark is not a dot in a ring")
	}
}

// A name is written whole on one line, else two, inside its place and clear
// of what is taken; a land too small for it has none.
func TestWhereANameGoes(t *testing.T) {
	t.Parallel()
	const name, px = "Kingdom of the Birch", 34
	n := Names{Canvas: plain(t, 1, 1), Room: image.Rect(0, 0, 1000, 600)}
	span := func(from, to int) Run { return Run{From: from, To: to, Y: 300} }
	box, written, ok := n.fits(name, px, span(200, 800))
	if !ok || len(written) != 1 || !box.In(n.Room) {
		t.Errorf("on wide land: %q in %v", written, box)
	}
	if _, written, ok = n.fits(name, px, span(450, 550)); !ok || len(written) != 2 {
		t.Errorf("on narrow land: %q", written)
	}
	if _, written, ok = n.fits(name, px, span(499, 501)); ok {
		t.Errorf("on a speck: %q", written)
	}
	if _, written, ok = n.fits(name, px, span(0, 100)); ok {
		t.Errorf("over the edge: %q", written)
	}
	n.Taken = []image.Rectangle{box}
	if _, written, ok = n.fits(name, px, span(200, 800)); ok {
		t.Errorf("on another name: %q", written)
	}
}

// Of two names in one place the first is written, at the first size that fits.
func TestNamesAreWritten(t *testing.T) {
	t.Parallel()
	const large, small = 80, 20
	c := plain(t, 400, 200)
	n := Names{Canvas: c, Room: c.Img.Rect, Sizes: []int{large, small}}
	n.Write("Nowhere", Run{From: 10, To: 10, Y: 100})
	if len(n.Taken) != 0 {
		t.Fatal("a name was written where its land does not show")
	}
	at := Run{From: 150, To: 250, Y: 100}
	n.Write("Birch Kingdom", at)
	n.Write("Ash", at)
	if len(n.Taken) != 1 || n.Taken[0].Dy() > large || count(c.Img, theme.Black) == 0 {
		t.Errorf("written in %v", n.Taken)
	}
}
