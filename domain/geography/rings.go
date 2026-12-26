package geography

import (
	"iter"
	"slices"
)

// Rings are all the rings of an atlas. What uses one names it by its number,
// so a border two lands share is kept once.
type Rings []Ring

// Land is a piece of the map: the numbers of its rings, holes among them, with
// the box round them all.
type Land struct {
	Rings []int
	Box   Box
}

// Land is the one made of the rings numbered of.
func (rs Rings) Land(of []int) Land {
	b := noBox()
	for _, n := range of {
		b = b.Join(rs[n].Box)
	}
	return Land{Rings: of, Box: b}
}

// Meets reports whether any of l lies within b.
func (rs Rings) Meets(l Land, b Box) bool {
	if !b.Meets(l.Box) {
		return false
	}
	if b.Holds(l.Box) {
		return true
	}
	for range rs.SidesIn(l, b) {
		return true
	}
	return rs.Covers(l, b)
}

// SidesIn are the sides of l's rings that pass through b.
func (rs Rings) SidesIn(l Land, b Box) iter.Seq2[Point, Point] {
	return func(yield func(p, q Point) bool) {
		for _, n := range l.Rings {
			r := rs[n]
			if !b.Meets(r.Box) {
				continue
			}
			for p, q := range r.Sides() {
				if b.crossedBy(p, q) && !yield(p, q) {
					return
				}
			}
		}
	}
}

// Covers reports whether l holds the middle of b.
func (rs Rings) Covers(l Land, b Box) bool {
	x, y := b.middle()
	return rs.Holds(l, x, y)
}

// Holds reports whether l is at x, y, in units: a line running east from there
// crosses its rings an odd number of times.
func (rs Rings) Holds(l Land, x, y float64) bool {
	if !l.Box.Meets(Box{x, y, x, y}) {
		return false
	}
	inside := false
	var at []float64
	for _, n := range l.Rings {
		at = rs[n].crossings(y, at[:0])
		for _, c := range at {
			if c > x {
				inside = !inside
			}
		}
	}
	return inside
}

// insideRows is how many lines across each ring Inside tries.
const insideRows = 9

// Inside is a place on l, in the widest part found, for a mark to stand on.
func (rs Rings) Inside(l Land) Place {
	var best, wide float64
	bestY := 0.0
	for _, n := range l.Rings {
		b := rs[n].Box
		for i := range insideRows {
			// Half a unit off the grid, a line passes through no corner.
			const off = 0.5
			y := off + float64(int((b.South*float64(insideRows-i)+b.North*float64(i))/insideRows))
			var at []float64
			for _, m := range l.Rings {
				at = rs[m].crossings(y, at)
			}
			slices.Sort(at)
			for j := 1; j < len(at); j += 2 {
				if w := at[j] - at[j-1]; w > wide {
					best, wide, bestY = at[j-1]+w/2, w, y
				}
			}
		}
	}
	return Place{best / UnitsPerDegree, bestY / UnitsPerDegree}
}
