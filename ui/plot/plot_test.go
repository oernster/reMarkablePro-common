package plot

import (
	"image"
	"image/color"
	"testing"
)

const side = 100

var (
	ground = color.RGBA{0xff, 0xff, 0xff, 0xff}
	paint  = color.RGBA{0xff, 0, 0, 0xff}
	ink    = color.RGBA{0, 0, 0, 0xff}
)

var whole = image.Rect(0, 0, side, side)

func frame() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	return img
}

func box(x0, y0, x1, y1 float32) Line { return Line{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} }

// count is how many pixels of img are col.
func count(img *image.RGBA, col color.RGBA) (n int) {
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			if img.RGBAAt(x, y) == col {
				n++
			}
		}
	}
	return n
}

// A shape fills the pixels whose middles it holds, its hole left alone, cut
// to the band; its longest run is told between the limits given.
func TestFill(t *testing.T) {
	t.Parallel()
	img := frame()
	b := NewBand(img, image.Rect(10, 10, 90, 90))
	ring := Shape{box(20, 20, 60, 50), box(30, 30, 40, 40)}
	if r := b.Fill(ring, paint, whole); r != (Run{20, 60, 20}) {
		t.Errorf("longest run %+v", r)
	}
	if n := count(img, paint); n != 40*30-10*10 {
		t.Errorf("%d pixels painted", n)
	}
	if r := b.Fill(ring, paint, image.Rect(0, 35, side, side)); r != (Run{20, 60, 40}) {
		t.Errorf("longest run lower down %+v", r)
	}
	img = frame()
	b = NewBand(img, image.Rect(10, 10, 90, 90))
	if r := b.Fill(Shape{box(-500, -500, 500, 500)}, paint, image.Rect(30, 0, 50, side)); r.Width() != 20 || count(img, paint) != 80*80 {
		t.Errorf("a shape past every side: run %+v, %d pixels", r, count(img, paint))
	}
	if r := b.Fill(Shape{box(-50, 20, 5, 40), box(200, 200, 300, 300)}, ink, whole); r.Width() != 0 || count(img, ink) != 0 {
		t.Errorf("one outside the band left %+v", r)
	}
}

// Two shapes sharing a side leave no pixel between them unpainted and none
// painted twice.
func TestNeighboursMeet(t *testing.T) {
	t.Parallel()
	a, b := Dot{31.3, -5}, Dot{57.9, 120}
	west := Shape{{{-5, -5}, a, b, {-5, 120}}}
	east := Shape{{a, {120, -5}, {120, 120}, b}}
	one, other := frame(), frame()
	NewBand(one, one.Rect).Fill(west, paint, whole)
	NewBand(other, other.Rect).Fill(east, paint, whole)
	if n := count(one, paint) + count(other, paint); n != side*side {
		t.Errorf("%d pixels painted of %d", n, side*side)
	}
}

func TestOutline(t *testing.T) {
	t.Parallel()
	img := frame()
	b := NewBand(img, img.Rect)
	b.Outline(Shape{{{20, 50}, {80, 50}}, {{10, 10}}, {{-50, 50}, {-20, 90}}}, 4)
	if count(img, ground) != side*side {
		t.Fatal("ink shows before it is painted")
	}
	b.Paint(ink)
	for _, c := range []struct {
		x, y int
		dark bool
	}{{50, 48, true}, {50, 51, true}, {50, 46, false}, {50, 53, false}, {10, 10, true}, {14, 10, false}, {2, 50, false}} {
		if got := img.RGBAAt(c.x, c.y); (got == ink) != c.dark || (!c.dark && got != ground) {
			t.Errorf("at %d, %d: %v", c.x, c.y, got)
		}
	}
	// A slanting line is soft at its edge and paints nothing the second time.
	before := count(img, ground)
	b.Paint(ink)
	if count(img, ground) != before {
		t.Error("ink was painted twice")
	}
	b.Outline(Shape{{{10, 90}, {90, 60}}}, 3)
	b.Paint(ink)
	if soft := side*side - count(img, ground) - count(img, ink); soft == 0 {
		t.Error("the line has no soft edge")
	}
}

// Strips drawn apart make the frame drawn whole.
func TestBandsJoin(t *testing.T) {
	t.Parallel()
	s := Shape{{{12.5, 8}, {91, 33.3}, {40, 95.7}}}
	draw := func(cuts ...int) *image.RGBA {
		img := frame()
		top := 0
		for _, y := range append(cuts, side) {
			b := NewBand(img, image.Rect(0, top, side, y))
			b.Fill(s, paint, whole)
			b.Outline(s, 3)
			b.Paint(ink)
			top = y
		}
		return img
	}
	if whole, parts := draw(), draw(17, 50, 51); string(whole.Pix) != string(parts.Pix) {
		t.Error("the strips differ from the whole")
	}
}

// A shape filled over an outline not yet painted hides it.
func TestAFillCoversWhatWasInked(t *testing.T) {
	t.Parallel()
	img := frame()
	b := NewBand(img, img.Rect)
	b.Outline(Shape{box(20, 20, 60, 60)}, 4)
	b.Fill(Shape{box(40, 0, 100, 100)}, paint, whole)
	b.Paint(ink)
	if img.RGBAAt(20, 40) != ink || img.RGBAAt(60, 40) != paint {
		t.Errorf("the outline is %v where bare and %v where covered", img.RGBAAt(20, 40), img.RGBAAt(60, 40))
	}
}

func TestTheBandsCoverTheBox(t *testing.T) {
	t.Parallel()
	img, box := frame(), image.Rect(3, 5, 90, 93)
	y := box.Min.Y
	for _, b := range Bands(img, box) {
		if b.box.Min.Y != y || b.box.Dx() != box.Dx() {
			t.Errorf("a band covers %v", b.box)
		}
		y = b.box.Max.Y
	}
	if y != box.Max.Y {
		t.Errorf("the bands end at %d", y)
	}
}
