package canvas

import (
	"image"
	"image/color"
	"math"
)

// pixelCentre is where a pixel's centre sits from its top-left corner.
const pixelCentre = 0.5

// view places a canvas's drawing on its image: a position is scaled about
// the image's origin then moved by origin; a size is scaled with it. The
// zero view draws everything where and as large as it is given.
type view struct {
	scale  float64
	origin image.Point
}

// Within is c drawing at scale into its image from origin: what is drawn at
// (x, y) lands at origin plus scale times (x, y), every size and width
// scaled with it, so a frame laid out for the whole image fits a smaller
// part of it, its text drawn at the smaller size rather than shrunk. A
// measure answers in the units the drawing is given in.
func (c Canvas) Within(scale float64, origin image.Point) Canvas {
	c.v = view{scale: scale, origin: origin}
	return c
}

// Centred is c drawing about the centre of r, a square of side span fitting
// it.
func (c Canvas) Centred(r image.Rectangle, span float64) Canvas {
	return c.Within(float64(min(r.Dx(), r.Dy()))/span, r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2)))
}

func (v view) k() float64 {
	if v.scale == 0 {
		return 1
	}
	return v.scale
}

func (v view) x(x float64) float64 { return float64(v.origin.X) + x*v.k() }
func (v view) y(y float64) float64 { return float64(v.origin.Y) + y*v.k() }

// rect is r on the image.
func (v view) rect(r image.Rectangle) image.Rectangle {
	return image.Rect(
		int(math.Round(v.x(float64(r.Min.X)))), int(math.Round(v.y(float64(r.Min.Y)))),
		int(math.Round(v.x(float64(r.Max.X)))), int(math.Round(v.y(float64(r.Max.Y)))))
}

// size is a type size on the image, never below one pixel.
func (v view) size(px int) int { return max(1, int(math.Round(float64(px)*v.k()))) }

// back is a length on the image in the drawing's units, rounded up so a
// measure never says text is narrower than it is.
func (v view) back(n int) int { return int(math.Ceil(float64(n) / v.k())) }

// Paint colours the image's pixels under box: at is asked about each one,
// with the pixel's centre in the drawing's units; it paints those it gives
// a colour for.
func (c Canvas) Paint(box image.Rectangle, at func(x, y float64) (color.RGBA, bool)) {
	r := c.v.rect(box).Intersect(c.Img.Bounds())
	k := c.v.k()
	for py := r.Min.Y; py < r.Max.Y; py++ {
		y := (float64(py) + pixelCentre - float64(c.v.origin.Y)) / k
		for px := r.Min.X; px < r.Max.X; px++ {
			x := (float64(px) + pixelCentre - float64(c.v.origin.X)) / k
			if col, ok := at(x, y); ok {
				c.Img.SetRGBA(px, py, col)
			}
		}
	}
}
