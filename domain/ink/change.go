package ink

import "math"

// Change moves, resizes, turns or mirrors ink: a point (x, y) goes to
// (ax + cy + e, bx + dy + f), its width times by.
type Change struct{ a, b, c, d, e, f, by float64 }

// Shift moves ink by dx and dy.
func Shift(dx, dy float64) Change { return Change{a: 1, d: 1, e: dx, f: dy, by: 1} }

// leastScale is the smallest ink may be made in one drag; a corner dragged
// onto the opposite one would leave nothing to drag back.
const leastScale = 0.05

// Resize takes the corner of ink at from to to, the point about staying where
// it is. Ink keeps its shape; past about it is mirrored.
func Resize(about, from, to Point) Change {
	along := func(at, from, to float64) float64 {
		if from == at {
			return 1
		}
		return (to - at) / (from - at)
	}
	sx, sy := along(about.X, from.X, to.X), along(about.Y, from.Y, to.Y)
	by := max(math.Abs(sx), math.Abs(sy), leastScale)
	sx, sy = math.Copysign(by, sx), math.Copysign(by, sy)
	return Change{a: sx, d: sy, e: about.X * (1 - sx), f: about.Y * (1 - sy), by: by}
}

// Turn turns ink about a point as far as from is from to, seen from it.
func Turn(about, from, to Point) Change {
	angle := math.Atan2(to.Y-about.Y, to.X-about.X) - math.Atan2(from.Y-about.Y, from.X-about.X)
	sin, cos := math.Sincos(angle)
	return Change{
		a: cos, b: sin, c: -sin, d: cos,
		e: about.X - cos*about.X + sin*about.Y, f: about.Y - sin*about.X - cos*about.Y, by: 1,
	}
}

func (c Change) of(p Point) Point {
	return Point{c.a*p.X + c.c*p.Y + c.e, c.b*p.X + c.d*p.Y + c.f, p.W * c.by}
}

// Changed is s with c done to it.
func (s Stroke) Changed(c Change) Stroke {
	points := make([]Point, len(s.Points))
	for i, p := range s.Points {
		points[i] = c.of(p)
	}
	return Drawn(s.Pen, s.Hue, points)
}

// ChangedAll is strokes with c done to each.
func ChangedAll(strokes []Stroke, c Change) []Stroke {
	out := make([]Stroke, len(strokes))
	for i, s := range strokes {
		out[i] = s.Changed(c)
	}
	return out
}
