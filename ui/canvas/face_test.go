package canvas

import (
	"image"
	"image/color"
	"testing"

	"golang.org/x/image/font"
)

func fontsFor(t *testing.T) *Fonts {
	t.Helper()
	f, err := NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// A remembered width is the font's own, asked once or many times.
func TestARememberedWidthIsTheFontsOwn(t *testing.T) {
	t.Parallel()
	f := fontsFor(t)
	kept := f.face(52, SerifBold).(measured)
	for range 2 {
		for _, s := range []string{"AVAST Tower Yo", "Göbekli Tepe", "x² ≤ 4"} {
			if got, want := font.MeasureString(kept, s), font.MeasureString(kept.Face, s); got != want {
				t.Errorf("%q measures %v, the font says %v", s, got, want)
			}
		}
	}
	if len(kept.widths) == 0 || len(kept.kerns) == 0 {
		t.Error("nothing was remembered")
	}
}

// The tallest letters and the deepest stay within a line's height of the
// baseline, which is what lets words off the image be left out.
func TestNoLetterReachesPastItsLine(t *testing.T) {
	t.Parallel()
	f := fontsFor(t)
	c := NewWhite(f, 1, 1)
	for _, st := range []Style{Sans, SansBold, SerifBold, SerifItalic} {
		for _, size := range []int{30, 52, 88} {
			reach := f.face(size, st).Metrics().Height.Ceil()
			if above, below := c.StyledInk("ẤÅǺŐgjpqy,()|Ģ", size, st); above >= reach || below >= reach {
				t.Errorf("%v at %d px: letters reach %d up and %d down of %d", st, size, above, below, reach)
			}
		}
	}
}

func TestAFontSaysWhichLettersItHas(t *testing.T) {
	t.Parallel()
	f := fontsFor(t)
	for r, want := range map[rune]bool{'A': true, 'é': true, 'Δ': true, '漢': false, 'अ': false} {
		if got := f.Has(r, Sans, SansBold, SerifBold, SerifItalic); got != want {
			t.Errorf("%c: has %v, want %v", r, got, want)
		}
	}
}

func TestDrawingOverAFrameKeepsWhatIsThere(t *testing.T) {
	t.Parallel()
	red := color.RGBA{0xff, 0, 0, 0xff}
	c := NewWhite(fontsFor(t), 20, 20)
	c.Fill(image.Rect(0, 0, 10, 10), red)
	Over(c.fonts, c.Img).Fill(image.Rect(10, 10, 20, 20), color.Black)
	if c.Img.RGBAAt(5, 5) != red || c.Img.RGBAAt(15, 15) != (color.RGBA{0, 0, 0, 0xff}) {
		t.Error("the frame was not drawn over in place")
	}
}

// A picture is cut to its space's shape about its centre: a picture four
// columns wide fitted to a square keeps its two middle columns.
func TestAPictureIsCroppedAboutItsCentre(t *testing.T) {
	t.Parallel()
	cols := []color.RGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255}}
	wide := image.NewRGBA(image.Rect(0, 0, 400, 100))
	for x := range 400 {
		for y := range 100 {
			wide.Set(x, y, cols[x/100])
		}
	}
	got := Fit(wide, image.Pt(100, 100))
	if l, r := got.RGBAAt(5, 50), got.RGBAAt(94, 50); l.G < 200 || r.B < 200 {
		t.Errorf("kept %v at the left and %v at the right", l, r)
	}
	tall := Fit(image.NewRGBA(image.Rect(0, 0, 100, 400)), image.Pt(200, 100))
	if tall.Rect.Size() != image.Pt(200, 100) {
		t.Errorf("a tall picture fitted to %v", tall.Rect)
	}
	if blank := Fit(image.NewRGBA(image.Rectangle{}), image.Pt(10, 10)); blank.RGBAAt(5, 5) != (color.RGBA{255, 255, 255, 255}) {
		t.Error("an empty picture was not white")
	}
}

// A tall picture of five bands fitted to one band's shape keeps the middle
// band, else the second from the top when a quarter of the cut comes off it.
func TestATallPictureCanKeepMoreOfItsTop(t *testing.T) {
	t.Parallel()
	const side, bands = 100, 5
	tall := image.NewRGBA(image.Rect(0, 0, side, side*bands))
	for y := range side * bands {
		for x := range side {
			tall.Set(x, y, color.RGBA{uint8(y / side), 0, 0, 255})
		}
	}
	size := image.Pt(side, side)
	for name, c := range map[string]struct {
		got  *image.RGBA
		band uint8
	}{"centre": {Fit(tall, size), 2}, "quarter": {FitFrom(tall, size, 25), 1}, "top": {FitFrom(tall, size, 0), 0}} {
		if first, last := c.got.RGBAAt(5, 5).R, c.got.RGBAAt(5, side-5).R; first != c.band || last != c.band {
			t.Errorf("%s: kept bands %d to %d, want %d", name, first, last, c.band)
		}
	}
}

// A frame handed back is drawn on again, white all over; one of another size is not.
func TestAFrameIsDrawnOnAgain(t *testing.T) {
	t.Parallel()
	f := fontsFor(t)
	first := NewWhite(f, 40, 30)
	first.Fill(first.Img.Bounds(), color.Black)
	f.Again(first.Img)
	second := NewWhite(f, 40, 30)
	if second.Img != first.Img {
		t.Error("the frame handed back was not drawn on")
	}
	for i, v := range second.Img.Pix {
		if v != 0xff {
			t.Fatalf("byte %d is %d, want white", i, v)
		}
	}
	if third := NewWhite(f, 40, 30); third.Img == second.Img {
		t.Error("a frame still in use was drawn on")
	}
	f.Again(second.Img)
	if other := NewWhite(f, 30, 40); other.Img.Rect.Dx() != 30 || other.Img.Rect.Dy() != 40 {
		t.Errorf("a frame of another size is %v", other.Img.Rect)
	}
}
