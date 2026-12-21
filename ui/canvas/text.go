package canvas

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// TextWidth measures a string at a size in pixels, in sans.
func (c Canvas) TextWidth(s string, size int, isBold bool) int {
	return c.StyledWidth(s, size, styleOf(isBold))
}

// TextHeight is how far a line of sans at a size reaches above and below
// its baseline, from the font's own metrics: what a box must hold for any
// word to sit inside it.
func (c Canvas) TextHeight(size int, isBold bool) (ascent, descent int) {
	m := c.fonts.face(c.v.size(size), styleOf(isBold)).Metrics()
	return c.v.back(m.Ascent.Ceil()), c.v.back(m.Descent.Ceil())
}

// StyledInk is how far s's own ink reaches above and below its baseline in
// a style at a size: the letters as drawn, not the font's line metrics,
// which leave room for accents and deeper descenders than s may have.
func (c Canvas) StyledInk(s string, size int, st Style) (above, below int) {
	b, _ := font.BoundString(c.fonts.face(c.v.size(size), st), s)
	return c.v.back(-b.Min.Y.Floor()), c.v.back(b.Max.Y.Ceil())
}

// StyledWidth measures a string at a size in pixels, in a style.
func (c Canvas) StyledWidth(s string, size int, st Style) int {
	return c.v.back(font.MeasureString(c.fonts.face(c.v.size(size), st), s).Ceil())
}

// Fits reports whether s fits a width at a size, in sans.
func (c Canvas) Fits(width, size int, isBold bool) func(string) bool {
	return c.StyledFits(width, size, styleOf(isBold))
}

// StyledFits reports whether s fits a width at a size, in a style.
func (c Canvas) StyledFits(width, size int, st Style) func(string) bool {
	return func(s string) bool { return c.StyledWidth(s, size, st) <= width }
}

// Text draws s in sans with its baseline at y, anchored at x; it returns the
// x where the text ends.
func (c Canvas) Text(s string, x, y, size int, isBold bool, col color.Color, a Anchor) int {
	return c.StyledText(s, x, y, size, styleOf(isBold), col, a)
}

// StyledText draws s in a style with its baseline at y, anchored at x; it
// returns the x where the text ends.
func (c Canvas) StyledText(s string, x, y, size int, st Style, col color.Color, a Anchor) int {
	f := c.fonts.face(c.v.size(size), st)
	w := font.MeasureString(f, s).Ceil()
	ix, iy := int(math.Round(c.v.x(float64(x)))), int(math.Round(c.v.y(float64(y))))
	switch a {
	case Middle:
		ix -= w / 2
	case End:
		ix -= w
	}
	d := font.Drawer{Dst: c.Img, Src: image.NewUniform(col), Face: f, Dot: fixed.P(ix, iy)}
	d.DrawString(s)
	return int(math.Ceil((float64(ix+w) - float64(c.v.origin.X)) / c.v.k()))
}
