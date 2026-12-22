package canvas

import (
	"image"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// measured is a face that remembers each letter's width and each pair's
// kerning: the font works both out afresh at every ask, which a long
// article's wrapping asks for hundreds of thousands of times.
type measured struct {
	font.Face
	widths map[rune]width
	kerns  map[[2]rune]fixed.Int26_6
}

// width is a letter's width and whether the font has it.
type width struct {
	w  fixed.Int26_6
	ok bool
}

func remember(f font.Face) measured {
	return measured{Face: f, widths: map[rune]width{}, kerns: map[[2]rune]fixed.Int26_6{}}
}

// GlyphAdvance is r's width.
func (m measured) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	got, ok := m.widths[r]
	if !ok {
		got.w, got.ok = m.Face.GlyphAdvance(r)
		m.widths[r] = got
	}
	return got.w, got.ok
}

// Kern is how much closer b sits after a than their widths alone say.
func (m measured) Kern(a, b rune) fixed.Int26_6 {
	pair := [2]rune{a, b}
	k, ok := m.kerns[pair]
	if !ok {
		k = m.Face.Kern(a, b)
		m.kerns[pair] = k
	}
	return k
}

// Has reports whether every one of styles has a letter for r, so a screen can
// leave out what would be drawn as an empty box.
func (f *Fonts) Has(r rune, styles ...Style) bool {
	var b sfnt.Buffer
	for _, st := range styles {
		if i, err := (*opentype.Font)(f.fonts[st]).GlyphIndex(&b, r); err != nil || i == 0 {
			return false
		}
	}
	return true
}

// Over is a canvas drawing on img, a frame already drawn, so an app can add
// its own parts to a shared screen.
func Over(f *Fonts, img *image.RGBA) Canvas { return Canvas{Img: img, fonts: f} }
