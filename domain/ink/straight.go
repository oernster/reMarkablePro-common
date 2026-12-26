package ink

import "math"

// What a stroke must be like to be taken for a shape, each a share of its size.
const (
	leastShape = 60   // units across; anything smaller is writing
	lineStray  = 0.06 // from the line between its ends, of its length
	mostGap    = 0.25 // between the ends of a closed shape, of its path
	shapeStray = 0.05 // of a closed shape's points, of its size on the average
	ovalSides  = 72
)

// Straightened is the line, triangle, rectangle or oval that points are
// nearest; false when they are near none.
func Straightened(points []Point) ([]Point, bool) {
	if len(points) < 2 {
		return nil, false
	}
	first, last := points[0], points[len(points)-1]
	width, path := first.W, 0.0
	for i, p := range points[1:] {
		width += p.W
		path += p.from(points[i])
	}
	width /= float64(len(points))
	b := Box{first.X, first.Y, first.X, first.Y} // of the line, not of its ink
	for _, p := range points {
		b = Box{min(b.X0, p.X), min(b.Y0, p.Y), max(b.X1, p.X), max(b.Y1, p.Y)}
	}
	size := math.Hypot(b.X1-b.X0, b.Y1-b.Y0)
	if size < leastShape {
		return nil, false
	}
	wide := func(corners ...Point) []Point {
		for i := range corners {
			corners[i].W = width
		}
		return corners
	}
	if long := first.from(last); long >= leastShape && furthest(points, first, last) <= lineStray*long {
		return wide(first, last), true
	}
	if first.from(last) > mostGap*path {
		return nil, false
	}
	three := triangle(points)
	if distance(three[2], three[0], three[1]) <= lineStray*size {
		return nil, false // there and back
	}
	var nearest []Point
	least := shapeStray * size
	for _, corners := range [][]Point{box(b), oval(b), three} {
		if stray := strays(points, corners); stray < least {
			nearest, least = corners, stray
		}
	}
	return wide(nearest...), nearest != nil
}

// furthest is how far the furthest of points is from the line from a to b.
func furthest(points []Point, a, b Point) (far float64) {
	for _, p := range points {
		far = max(far, distance(p, a, b))
	}
	return far
}

// strays is how far points and a shape's corners are from each other on the
// average: a stroke along two sides of a rectangle is no rectangle, so its
// corners count too.
func strays(points, corners []Point) float64 {
	sum := 0.0
	for _, p := range points {
		sum += off(p, corners)
	}
	missed := 0.0
	for _, c := range corners {
		missed += off(c, points)
	}
	return max(sum/float64(len(points)), missed/float64(len(corners))/2)
}

// off is how far p is from the nearest part of a line.
func off(p Point, line []Point) float64 {
	near := math.Inf(1)
	for i := range line[1:] {
		near = min(near, distance(p, line[i], line[i+1]))
	}
	return near
}

func box(b Box) []Point {
	return []Point{{X: b.X0, Y: b.Y0}, {X: b.X1, Y: b.Y0}, {X: b.X1, Y: b.Y1}, {X: b.X0, Y: b.Y1}, {X: b.X0, Y: b.Y0}}
}

func oval(b Box) []Point {
	c, out := b.Centre(), make([]Point, ovalSides+1)
	for i := range out {
		sin, cos := math.Sincos(2 * math.Pi * float64(i%ovalSides) / ovalSides)
		out[i] = Point{X: c.X + (b.X1-b.X0)/2*cos, Y: c.Y + (b.Y1-b.Y0)/2*sin}
	}
	return out
}

// triangle is the one with the corners of a stroke that reach the furthest:
// the point furthest from its start, the one furthest from that, then the one
// furthest from the line between them.
func triangle(points []Point) []Point {
	reach := func(far func(Point) float64) (at Point) {
		most := -1.0
		for _, p := range points {
			if d := far(p); d > most {
				at, most = p, d
			}
		}
		return at
	}
	a := reach(points[0].from)
	b := reach(a.from)
	c := reach(func(p Point) float64 { return distance(p, a, b) })
	return []Point{a, b, c, a}
}
