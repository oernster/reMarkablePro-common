// Package geography is the shape of a map whatever is told on it: lands and the
// rings round them, who is at a place, the part of the world in view and where
// each place of it is drawn. It imports the standard library only.
package geography

import (
	"iter"
	"math"
)

// UnitsPerDegree is the grid the borders are kept on: 0.02 of a degree, about
// two kilometres. Neighbours are put on the one grid, so a border they share
// in the source stays shared.
const UnitsPerDegree = 50

// Point is a corner of a border: units east of Greenwich and north of the
// equator.
type Point struct{ X, Y int16 }

// Place is a spot on the map in degrees, east and north.
type Place struct{ Lon, Lat float64 }

// Place is p in degrees.
func (p Point) Place() Place {
	return Place{float64(p.X) / UnitsPerDegree, float64(p.Y) / UnitsPerDegree}
}

// Units is p on the borders' grid.
func (p Place) Units() (x, y float64) { return p.Lon * UnitsPerDegree, p.Lat * UnitsPerDegree }

// Box is an upright rectangle on the map, in units.
type Box struct{ West, South, East, North float64 }

// noBox holds nothing; joined to another box it gives that box.
func noBox() Box { return Box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)} }

// Join is the smallest box holding both.
func (b Box) Join(o Box) Box {
	return Box{min(b.West, o.West), min(b.South, o.South), max(b.East, o.East), max(b.North, o.North)}
}

// Meets reports whether the boxes share a spot.
func (b Box) Meets(o Box) bool {
	return b.West <= o.East && o.West <= b.East && b.South <= o.North && o.South <= b.North
}

// Holds reports whether o lies within b.
func (b Box) Holds(o Box) bool {
	return b.West <= o.West && o.East <= b.East && b.South <= o.South && o.North <= b.North
}

func (b Box) middle() (x, y float64) {
	const half = 2
	return (b.West + b.East) / half, (b.South + b.North) / half
}

// Middle is the place in the middle of b.
func (b Box) Middle() Place {
	x, y := b.middle()
	return Place{x / UnitsPerDegree, y / UnitsPerDegree}
}

// crossedBy reports whether the line from p to q passes through b.
func (b Box) crossedBy(p, q Point) bool {
	px, py, qx, qy := float64(p.X), float64(p.Y), float64(q.X), float64(q.Y)
	if !b.Meets(Box{min(px, qx), min(py, qy), max(px, qx), max(py, qy)}) {
		return false
	}
	side := func(x, y float64) float64 { return (qx-px)*(y-py) - (qy-py)*(x-px) }
	ws, wn, es, en := side(b.West, b.South), side(b.West, b.North), side(b.East, b.South), side(b.East, b.North)
	return min(ws, wn, es, en) <= 0 && max(ws, wn, es, en) >= 0
}

// Ring is a closed line: a coast, a border round a piece of land, else round
// a hole in one. Its last corner joins its first.
type Ring struct {
	Corners []Point
	Box     Box
}

// NewRing is the ring round corners.
func NewRing(corners []Point) Ring {
	b := noBox()
	for _, p := range corners {
		x, y := float64(p.X), float64(p.Y)
		b = b.Join(Box{x, y, x, y})
	}
	return Ring{Corners: corners, Box: b}
}

// Sides are the ring's sides in order.
func (r Ring) Sides() iter.Seq2[Point, Point] {
	return func(yield func(p, q Point) bool) {
		last := r.Corners[len(r.Corners)-1]
		for _, p := range r.Corners {
			if !yield(last, p) {
				return
			}
			last = p
		}
	}
}

// crossings are where the ring crosses the line running east at y, in no
// order.
func (r Ring) crossings(y float64, into []float64) []float64 {
	if y < r.Box.South || y > r.Box.North {
		return into
	}
	for p, q := range r.Sides() {
		if (float64(p.Y) > y) != (float64(q.Y) > y) {
			into = append(into, float64(p.X)+(y-float64(p.Y))*(float64(q.X)-float64(p.X))/(float64(q.Y)-float64(p.Y)))
		}
	}
	return into
}
