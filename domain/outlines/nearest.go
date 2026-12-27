package outlines

import "math"

// Of is a part of the stage by its name; nil for none.
func (s Stage) Of(name string) *Part {
	for i := range s.Parts {
		if s.Parts[i].Name == name {
			return &s.Parts[i]
		}
	}
	return nil
}

// Nearest is p where the part covers it, else the place on the part's edge nearest to it: a line
// drawn to it ends on the part however far that has moved.
func (p Part) Nearest(to Point) Point {
	best, least := to, math.Inf(1)
	for _, s := range p.Shapes {
		if inside(s.Outline, to) && !s.holed(to) {
			return to
		}
		for _, ring := range append([][]Point{s.Outline}, s.Holes...) {
			for i, a := range ring {
				if q, far := toLine(a, ring[(i+1)%len(ring)], to); far < least {
					best, least = q, far
				}
			}
		}
	}
	return best
}
