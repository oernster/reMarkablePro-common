// Package outlines is a mechanism as it is drawn: its parts as filled outlines at each of the
// positions it passes through, with what tells whether two of them lie over each other.
package outlines

import "math"

// Point is a place on a drawing: across to the right, then up, in the drawing's own units.
type Point [2]float64

// Shape is a filled outline with the holes in it.
type Shape struct {
	Outline []Point
	Holes   [][]Point `json:",omitempty"`
}

// Part is one piece at one stage. Parts of one Body move as one; those of one Plane lie at one
// depth, so that they can touch. Colour is empty for a piece that is drawn as its line alone.
type Part struct {
	Name, Body, Plane, Colour string
	Shapes                    []Shape
}

// Stage is one of the positions a mechanism passes through, its parts from back to front.
type Stage struct {
	Name  string
	Parts []Part
}

// Works is a stage in its box: left, foot, right and head.
type Works struct {
	Stage Stage
	Box   [4]float64
}

// Line is how wide the line round a part is drawn: two parts may lie over each other by no
// more.
const Line = 0.5

// Clash is how deep a corner of a part lies inside another part of its plane that is not of
// its body, at the worst, with the names of the two. No clash is 0.
func (s Stage) Clash() (deep float64, a, b string) {
	for i, p := range s.Parts {
		for j, q := range s.Parts {
			if i == j || p.Plane != q.Plane || p.Body == q.Body {
				continue
			}
			for _, x := range p.Shapes {
				for _, y := range q.Shapes {
					if d := x.within(y); d > deep {
						deep, a, b = d, p.Name, q.Name
					}
				}
			}
		}
	}
	return deep, a, b
}

// within is how deep a corner of a shape lies inside another, at the worst.
func (s Shape) within(other Shape) (deep float64) {
	for _, p := range s.Outline {
		if inside(other.Outline, p) && !other.holed(p) {
			deep = max(deep, other.edge(p))
		}
	}
	return deep
}

// holed says that a point lies in one of the shape's holes.
func (s Shape) holed(p Point) bool {
	for _, h := range s.Holes {
		if inside(h, p) {
			return true
		}
	}
	return false
}

// edge is how far a point is from the nearest edge of a shape or of its holes.
func (s Shape) edge(p Point) float64 {
	least := toRing(s.Outline, p)
	for _, h := range s.Holes {
		least = min(least, toRing(h, p))
	}
	return least
}

// inside says that a closed ring goes round a point.
func inside(ring []Point, p Point) (in bool) {
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1]) {
			in = !in
		}
	}
	return in
}

// toRing is how far a point is from a closed ring.
func toRing(ring []Point, p Point) float64 {
	least := math.Inf(1)
	for i, a := range ring {
		_, far := toLine(a, ring[(i+1)%len(ring)], p)
		least = min(least, far)
	}
	return least
}

// toLine is the place on the line from a to b nearest to a point, with how far that is.
func toLine(a, b, p Point) (Point, float64) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	along := 0.0
	if long := dx*dx + dy*dy; long > 0 {
		along = min(max(((p[0]-a[0])*dx+(p[1]-a[1])*dy)/long, 0), 1)
	}
	at := Point{a[0] + along*dx, a[1] + along*dy}
	return at, math.Hypot(p[0]-at[0], p[1]-at[1])
}
