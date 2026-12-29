package canvas

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Upward draws s in a style from its foot up, as the words over a narrow column stand: turned a quarter to
// the left, with its baseline at x and its first letter at y.
func (c Canvas) Upward(s string, x, y, size int, st Style, col color.Color) {
	f, ix, iy, _ := c.place(s, x, y, size, st, Start)
	b, _ := font.BoundString(f, s)
	level := image.NewAlpha(image.Rect(b.Min.X.Floor(), b.Min.Y.Floor(), b.Max.X.Ceil(), b.Max.Y.Ceil()))
	d := font.Drawer{Dst: level, Src: image.Opaque, Face: f, Dot: fixed.P(0, 0)}
	d.DrawString(s)
	r := level.Rect
	stood := image.NewAlpha(image.Rect(ix+r.Min.Y, iy-r.Max.X+1, ix+r.Max.Y, iy-r.Min.X+1))
	for py := r.Min.Y; py < r.Max.Y; py++ {
		for px := r.Min.X; px < r.Max.X; px++ {
			stood.SetAlpha(ix+py, iy-px, level.AlphaAt(px, py))
		}
	}
	draw.DrawMask(c.Img, stood.Rect, image.NewUniform(col), image.Point{}, stood, stood.Rect.Min, draw.Over)
}
