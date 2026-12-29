package canvas

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// Panel draws a rounded outline of the given width, filled when fill is set.
func (c Canvas) Panel(r image.Rectangle, rad, width float64, fill, edge color.Color) {
	line, corner := int(width), int(math.Ceil(max(rad, width)))
	switch {
	case c.v.k() != 1 || float64(line) != width && rad > 0:
		c.traced(r, r, rad, width, fill, edge)
	case rad == 0:
		c.square(r, line, fill, edge)
	case 2*corner >= min(r.Dx(), r.Dy()):
		c.traced(r, r, rad, width, fill, edge)
	default:
		// Only the strips that hold the corners have a curve to trace.
		top, foot := r, r
		top.Max.Y, foot.Min.Y = r.Min.Y+corner, r.Max.Y-corner
		c.traced(r, top, rad, width, fill, edge)
		c.traced(r, foot, rad, width, fill, edge)
		c.between(image.Rect(r.Min.X, top.Max.Y, r.Max.X, foot.Min.Y), line, fill, edge)
	}
}

// traced is the strip of a panel on r that lies in part, which reaches from side to side.
func (c Canvas) traced(r, part image.Rectangle, rad, width float64, fill, edge color.Color) {
	within := func(pts [][2]float64) [][2]float64 {
		for i := range pts {
			pts[i][1] = min(max(pts[i][1], float64(part.Min.Y)), float64(part.Max.Y))
		}
		return pts
	}
	if fill != nil {
		c.Polygon(within(RoundRectPoints(r, rad)), fill)
	}
	inner := r.Inset(int(width))
	c.Shape(edge, part, func(p Pen) {
		PolygonPath(p, within(RoundRectPoints(r, rad)))
		PolygonPath(p, reversed(within(RoundRectPoints(inner, max(rad-width, 0)))))
	})
}

// square is Panel with square corners on whole pixels, where there is no
// curve to trace: filling took a fifth of the time on the tablet.
func (c Canvas) square(r image.Rectangle, width int, fill, edge color.Color) {
	in := r.Inset(width)
	if in.Empty() {
		c.over(r, edge)
		return
	}
	c.over(image.Rect(r.Min.X, r.Min.Y, r.Max.X, in.Min.Y), edge)
	c.over(image.Rect(r.Min.X, in.Max.Y, r.Max.X, r.Max.Y), edge)
	c.between(image.Rect(r.Min.X, in.Min.Y, r.Max.X, in.Max.Y), width, fill, edge)
}

// between is the part of a panel with nothing but its two upright sides.
func (c Canvas) between(r image.Rectangle, width int, fill, edge color.Color) {
	left, right := r.Min.X+width, r.Max.X-width
	if fill != nil {
		c.over(image.Rect(left, r.Min.Y, right, r.Max.Y), fill)
	}
	c.over(image.Rect(r.Min.X, r.Min.Y, left, r.Max.Y), edge)
	c.over(image.Rect(right, r.Min.Y, r.Max.X, r.Max.Y), edge)
}

func (c Canvas) over(r image.Rectangle, col color.Color) {
	draw.Draw(c.Img, c.v.rect(r), image.NewUniform(col), image.Point{}, draw.Over)
}
