package atlas

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Placed is where a drawing's points go on a page: its box fitted into a place, its heights
// upward. The point Left, Foot of the drawing stands at X, Y, Tall below the top; Scale is how
// many pixels one of its units takes. Lying turns it on its right side.
type Placed struct {
	Left, Foot, Scale, X, Y float64
	Tall                    float64
	Lying                   bool
}

// PlaceBox fits a box, given as left, foot, right and head, into the middle of r. in is the part
// of r it fills.
func PlaceBox(box [4]float64, r image.Rectangle, lying bool) (at Placed, in image.Rectangle) {
	left, foot, right, head := box[0], box[1], box[2], box[3]
	if lying {
		left, foot, right, head = foot, -right, head, -left
	}
	w, h := right-left, head-foot
	at = Placed{Left: left, Foot: foot, Scale: math.Min(float64(r.Dx())/w, float64(r.Dy())/h), Tall: h, Lying: lying}
	at.X = float64(r.Min.X) + (float64(r.Dx())-w*at.Scale)/2
	at.Y = float64(r.Min.Y) + (float64(r.Dy())-h*at.Scale)/2
	return at, canvas.Bounds([][2]float64{{at.X, at.Y}, {at.X + w*at.Scale, at.Y + h*at.Scale}})
}

// To is where a point of the drawing is on the page.
func (at Placed) To(p outlines.Point) [2]float64 {
	if at.Lying {
		p = outlines.Point{p[1], -p[0]}
	}
	return [2]float64{at.X + (p[0]-at.Left)*at.Scale, at.Y + (at.Tall-(p[1]-at.Foot))*at.Scale}
}

// Ring is where the points of a ring are.
func (at Placed) Ring(of []outlines.Point) [][2]float64 {
	out := make([][2]float64, len(of))
	for i, p := range of {
		out[i] = at.To(p)
	}
	return out
}

// Works draws a stage of a mechanism in the middle of r, each part with a line of a width round
// it. It answers where the stage's points are, for what is drawn over it.
func (s *Sheet) Works(of outlines.Works, r image.Rectangle, width float64, lying bool) Placed {
	at, in := PlaceBox(of.Box, r, lying)
	on := *s
	on.Img = s.Img.SubImage(in).(*image.RGBA)
	on.Stage(of.Stage, at, width)
	return at
}

// Stage draws the parts of a stage where their points go.
func (s *Sheet) Stage(of outlines.Stage, at Placed, width float64) {
	for _, p := range of.Parts {
		for _, shape := range p.Shapes {
			s.piece(at, shape, fillOf(p), width)
		}
	}
}

// fillOf is what a part is filled with: nothing for one that is drawn as its line alone.
func fillOf(p outlines.Part) color.Color {
	if p.Colour == "" {
		return nil
	}
	return theme.Named(p.Colour)
}

// piece draws one shape: its fill, its holes left out, then the line round each edge.
func (s *Sheet) piece(at Placed, of outlines.Shape, fill color.Color, width float64) {
	outline := wound(at.Ring(of.Outline), true)
	holes := make([][][2]float64, len(of.Holes))
	for i, h := range of.Holes {
		holes[i] = wound(at.Ring(h), false)
	}
	if fill != nil {
		s.Shape(fill, canvas.Bounds(outline), func(p canvas.Pen) {
			canvas.PolygonPath(p, outline)
			for _, h := range holes {
				canvas.PolygonPath(p, h)
			}
		})
	}
	for _, ring := range append(holes, outline) {
		s.Round(ring, width)
	}
}

// wound is a ring that goes round clockwise on the page or the other way.
func wound(ring [][2]float64, clockwise bool) [][2]float64 {
	twice := 0.0
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		twice += a[0]*b[1] - b[0]*a[1]
	}
	if (twice > 0) == clockwise {
		return ring
	}
	out := make([][2]float64, len(ring))
	for i, p := range ring {
		out[len(ring)-1-i] = p
	}
	return out
}

// Round draws the line round a ring in one shape: a line at a time took too long for a wheel of
// a hundred teeth.
func (s *Sheet) Round(ring [][2]float64, width float64) { s.Edged(ring, width, theme.Black) }

// Edged is Round in a colour.
func (s *Sheet) Edged(ring [][2]float64, width float64, col color.Color) {
	box := canvas.Bounds(ring).Inset(-int(math.Ceil(width)))
	s.Shape(col, box, func(p canvas.Pen) {
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			dx, dy := b[0]-a[0], b[1]-a[1]
			canvas.CirclePath(p, a[0], a[1], width/2, true)
			if long := math.Hypot(dx, dy); long > 0 {
				nx, ny := -dy/long*width/2, dx/long*width/2
				canvas.PolygonPath(p, [][2]float64{{a[0] - nx, a[1] - ny}, {b[0] - nx, b[1] - ny}, {b[0] + nx, b[1] + ny}, {a[0] + nx, a[1] + ny}})
			}
		}
	})
}
