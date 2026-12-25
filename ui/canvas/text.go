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
// returns the x where the text ends. A line wholly above or below the image is
// not drawn, so drawing a part of a frame again costs that part's words alone.
func (c Canvas) StyledText(s string, x, y, size int, st Style, col color.Color, a Anchor) int {
	f, ix, iy, end := c.place(s, x, y, size, st, a)
	// A whole line's height either way is more than any letter reaches.
	if reach, b := f.Metrics().Height.Ceil(), c.Img.Bounds(); iy+reach < b.Min.Y || iy-reach > b.Max.Y {
		return end
	}
	d := font.Drawer{Dst: c.Img, Src: image.NewUniform(col), Face: f, Dot: fixed.P(ix, iy)}
	d.DrawString(s)
	return end
}

// solidCover is how much of a pixel a glyph must cover for SolidText to
// fill it: half, the rule screens.Solid trims a picture by.
const solidCover = 0x80

// SolidText draws s as StyledText does with no blended edge: each
// pixel the glyphs cover at least half of takes col exactly; the rest are
// left as they were. Thin coloured text blended with white reads lighter
// than the colour it names, as a chart's key beside its line does.
func (c Canvas) SolidText(s string, x, y, size int, st Style, col color.Color, a Anchor) int {
	f, ix, iy, end := c.place(s, x, y, size, st, a)
	b, _ := font.BoundString(f, s)
	r := image.Rect(ix+b.Min.X.Floor(), iy+b.Min.Y.Floor(), ix+b.Max.X.Ceil(), iy+b.Max.Y.Ceil()).Intersect(c.Img.Bounds())
	mask := image.NewAlpha(r)
	d := font.Drawer{Dst: mask, Src: image.Opaque, Face: f, Dot: fixed.P(ix, iy)}
	d.DrawString(s)
	for py := r.Min.Y; py < r.Max.Y; py++ {
		for px := r.Min.X; px < r.Max.X; px++ {
			if mask.AlphaAt(px, py).A >= solidCover {
				c.Img.Set(px, py, col)
			}
		}
	}
	return end
}

// place is where s starts in the image for an anchor at x with its
// baseline at y: the face to draw it in, the dot's image coordinates and
// the x, in the canvas's units, where it ends.
func (c Canvas) place(s string, x, y, size int, st Style, a Anchor) (f font.Face, ix, iy, end int) {
	f = c.fonts.face(c.v.size(size), st)
	w := font.MeasureString(f, s).Ceil()
	ix, iy = int(math.Round(c.v.x(float64(x)))), int(math.Round(c.v.y(float64(y))))
	switch a {
	case Middle:
		ix -= w / 2
	case End:
		ix -= w
	}
	return f, ix, iy, int(math.Ceil((float64(ix+w) - float64(c.v.origin.X)) / c.v.k()))
}
