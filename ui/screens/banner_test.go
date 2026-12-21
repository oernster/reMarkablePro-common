package screens

import (
	"image"
	"image/color"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// inkRows is the first and last row holding ink.
func inkRows(c canvas.Canvas) (top, bottom int) {
	top, bottom = -1, -1
	b := c.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if r, g, bl, _ := c.Img.At(x, y).RGBA(); r != 0xffff || g != 0xffff || bl != 0xffff {
				if top < 0 {
					top = y
				}
				bottom = y
				break
			}
		}
	}
	return top, bottom
}

// TestTheBannerLogoSpansTheBannersText draws a title and a subtitle; the
// logo starts on the title's highest ink and ends on the subtitle's lowest,
// within a pixel, in each style the apps use, as wide as a two-by-one mark
// makes it.
func TestTheBannerLogoSpansTheBannersText(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const left, width, height = 10, 900, 300
	mark := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for _, s := range []struct{ title, subtitle canvas.Style }{
		{canvas.SansBold, canvas.Sans},
		{canvas.SerifBold, canvas.SerifItalic},
	} {
		title := BannerLine{Text: "Sample App", Y: 100, Px: ChoiceTitlePx, Style: s.title}
		subtitle := BannerLine{Text: "Your sample at a glance", Y: 170, Px: aboutPx, Style: s.subtitle}
		c := canvas.NewWhite(fonts, width, height)
		for _, l := range []BannerLine{title, subtitle} {
			c.StyledText(l.Text, width/2, l.Y, l.Px, l.Style, theme.Black, canvas.Middle)
		}
		top, bottom := inkRows(c)
		r := BannerLogo(c, mark, left, title, subtitle)
		if r.Min.X != left || abs(r.Dx()-2*r.Dy()) > 1 {
			t.Errorf("%v: %v is not two by one at %d", s, r, left)
		}
		if abs(r.Min.Y-top) > 1 || abs(r.Max.Y-1-bottom) > 1 {
			t.Errorf("%v: logo rows %d to %d, text ink %d to %d", s, r.Min.Y, r.Max.Y-1, top, bottom)
		}
	}
}

// TestSolidTrimsTheMarkAndLeavesFaintPixelsOut places a solid block and a
// faint stray pixel; the mark is the block alone.
func TestSolidTrimsTheMarkAndLeavesFaintPixelsOut(t *testing.T) {
	t.Parallel()
	img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	img.Set(2, 2, color.NRGBA{A: solidAlpha>>8 - 1})
	block := image.Rect(20, 30, 60, 90)
	for y := block.Min.Y; y < block.Max.Y; y++ {
		for x := block.Min.X; x < block.Max.X; x++ {
			img.Set(x, y, color.NRGBA{A: solidAlpha >> 8})
		}
	}
	if got := Solid(img).Bounds(); got != block {
		t.Errorf("mark %v, want %v", got, block)
	}
}

// uncuttable is an image without SubImage.
type uncuttable struct{ image.Image }

// TestSolidAnswersWholeWhatItCannotTrim checks a clear image and one that
// cannot be cut.
func TestSolidAnswersWholeWhatItCannotTrim(t *testing.T) {
	t.Parallel()
	clear := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	if got := Solid(clear); got != image.Image(clear) {
		t.Errorf("clear image answered %v", got.Bounds())
	}
	solid := image.NewUniform(color.Black)
	odd := uncuttable{image.NewRGBA(image.Rect(0, 0, 4, 4))}
	odd.Image.(*image.RGBA).Set(1, 1, solid.C)
	if got := Solid(odd); got != image.Image(odd) {
		t.Errorf("uncuttable image answered %v", got.Bounds())
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
