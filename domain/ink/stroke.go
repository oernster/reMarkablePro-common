// Package ink is handwriting: strokes of nine pens on the layers of a page, how
// they are rubbed out, circled, moved and straightened, all in the page's own
// units. Nothing here changes in place: each change answers a new value, which
// is what lets a page be undone and saved while it is written on.
package ink

import (
	"math"
	"slices"
)

// The size of a page in its own units: the pixels it takes with the tablet
// held upright.
const (
	Width  = 1620
	Height = 1890
)

// Point is a place on a stroke with the width of the ink there.
type Point struct{ X, Y, W float64 }

func (p Point) from(q Point) float64 { return math.Hypot(p.X-q.X, p.Y-q.Y) }

// towards is the point a share of the way from p to q.
func (p Point) towards(q Point, share float64) Point {
	mix := func(a, b float64) float64 { return a + (b-a)*share }
	return Point{mix(p.X, q.X), mix(p.Y, q.Y), mix(p.W, q.W)}
}

// Box is an area of the page; the zero one is nowhere.
type Box struct{ X0, Y0, X1, Y1 float64 }

// Whole is the whole page.
var Whole = Box{0, 0, Width, Height}

// Empty reports whether b is nowhere.
func (b Box) Empty() bool { return b.X1 <= b.X0 || b.Y1 <= b.Y0 }

// With is the area holding b and o.
func (b Box) With(o Box) Box {
	if b.Empty() {
		return o
	}
	if o.Empty() {
		return b
	}
	return Box{min(b.X0, o.X0), min(b.Y0, o.Y0), max(b.X1, o.X1), max(b.Y1, o.Y1)}
}

// Meets reports whether b and o share any of the page.
func (b Box) Meets(o Box) bool {
	return !b.Empty() && !o.Empty() && b.X0 < o.X1 && o.X0 < b.X1 && b.Y0 < o.Y1 && o.Y0 < b.Y1
}

// Shared is what b and o both cover, empty for nothing.
func (b Box) Shared(o Box) Box {
	if !b.Meets(o) {
		return Box{}
	}
	return Box{max(b.X0, o.X0), max(b.Y0, o.Y0), min(b.X1, o.X1), min(b.Y1, o.Y1)}
}

// Has reports whether p is in b.
func (b Box) Has(p Point) bool { return p.X >= b.X0 && p.X < b.X1 && p.Y >= b.Y0 && p.Y < b.Y1 }

// Grown is b with by more at each side.
func (b Box) Grown(by float64) Box {
	if b.Empty() {
		return b
	}
	return Box{b.X0 - by, b.Y0 - by, b.X1 + by, b.Y1 + by}
}

// Centre is the middle of b.
func (b Box) Centre() Point { return Point{X: (b.X0 + b.X1) / 2, Y: (b.Y0 + b.Y1) / 2} }

// Around is the area the ink of points covers.
func Around(points []Point) Box {
	const edge = 1 // for the pixels a line's edge falls in
	var b Box
	for _, p := range points {
		r := p.W/2 + edge
		b = b.With(Box{p.X - r, p.Y - r, p.X + r, p.Y + r})
	}
	return b
}

// Hue is a colour of ink.
type Hue int

const (
	Black Hue = iota
	Grey
	White
	Blue
	Red
	Green
	Yellow
	Cyan
	Magenta
	Orange
	Hues // the number of them
)

// Stroke is one line of ink, from the pen touching the page to its lifting.
type Stroke struct {
	Pen    Pen
	Hue    Hue
	Points []Point
	box    Box
}

// Drawn is the stroke of a pen through points, which are its own from then on.
func Drawn(p Pen, h Hue, points []Point) Stroke {
	return Stroke{Pen: p, Hue: h, Points: points, box: Around(points)}
}

// Box is the area the stroke covers.
func (s Stroke) Box() Box { return s.box }

// Covered is the area strokes cover.
func Covered(strokes []Stroke) (b Box) {
	for _, s := range strokes {
		b = b.With(s.box)
	}
	return b
}

// distance is how far p is from the line from a to b.
func distance(p, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	along := 0.0
	if long := dx*dx + dy*dy; long > 0 {
		along = min(max(((p.X-a.X)*dx+(p.Y-a.Y)*dy)/long, 0), 1)
	}
	return p.from(Point{X: a.X + along*dx, Y: a.Y + along*dy})
}

// each visits a stroke's own points with places between them no further apart
// than step; own tells which is which.
func (s Stroke) each(step float64, visit func(p Point, own bool)) {
	for i, p := range s.Points {
		if i > 0 {
			last := s.Points[i-1]
			for n, of := 1, int(math.Ceil(last.from(p)/step)); n < of; n++ {
				visit(last.towards(p, float64(n)/float64(of)), false)
			}
		}
		visit(p, true)
	}
}

// rubbed is what is left of s once a rubber of radius r went from a to b (its
// ends are strokes of their own), with whether it took any.
func (s Stroke) rubbed(a, b Point, r float64) (left []Stroke, any bool) {
	const fine = 2 // how closely a line is looked at where the rubber passes
	path := Around([]Point{a, b}).Grown(r)
	if !path.Meets(s.box) {
		return nil, false
	}
	var run []Point
	var last Point // the last place looked at, when it stays and is not in run
	loose := false
	end := func() {
		if loose {
			run = append(run, last)
		}
		if len(run) > 1 || len(run) == 1 && len(s.Points) == 1 {
			left = append(left, Drawn(s.Pen, s.Hue, slices.Clone(run)))
		}
		run, loose = nil, false
	}
	s.each(fine, func(p Point, own bool) {
		if distance(p, a, b) <= r+p.W/2 {
			any = true
			end()
			return
		}
		if own || run == nil {
			run, loose = append(run, p), false
		} else {
			last, loose = p, true
		}
	})
	if !any {
		return nil, false
	}
	end()
	return left, true
}

// Within reports whether p is inside the loop drawn round, its ends joined.
func Within(loop []Point, p Point) bool {
	in := false
	for i, a := range loop {
		b := loop[(i+1)%len(loop)]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// circled reports whether more than half of s is inside a loop.
func (s Stroke) circled(loop []Point) bool {
	const step = 4
	in, all := 0, 0
	s.each(step, func(p Point, _ bool) {
		all++
		if Within(loop, p) {
			in++
		}
	})
	return 2*in > all
}
