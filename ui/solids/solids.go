// Package solids draws the atoms of a crystal, a sheet or a molecule into a part of a
// page: balls with their joins between them and the edges of their cells behind, seen
// from a corner, square on or along an edge. The balls show where atoms are, not how
// large they are. Each app gives the colours of its elements.
package solids

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// View is how a solid is looked at.
type View int

const (
	FromCorner View = iota
	SquareOn
	// AlongEdge looks along the third edge of a cell, whatever its angles.
	AlongEdge
)

// Place is a point turned to face the reader: across, down and how near it is.
type Place [3]float64

// Turned answers how to turn a point that is set about by some radians and then
// tipped towards the reader by some more.
func Turned(about, tilt float64) func(solid.Point) Place {
	sa, ca := math.Sincos(about)
	sb, cb := math.Sincos(tilt)
	return func(p solid.Point) Place {
		u, w := p[0]*ca+p[1]*sa, p[1]*ca-p[0]*sa
		return Place{u, -(p[2]*cb + w*sb), p[2]*sb - w*cb}
	}
}

// facing answers how to turn a solid's points for a view.
func facing(shape solid.Shape, m solid.Model, v View) func(solid.Point) Place {
	const about, tilt, turned = 0.42, 0.32, 0.35 // radians
	flat := func(p solid.Point) Place { return Place{p[0], -p[1], p[2]} }
	switch {
	case shape == solid.Molecule && v == FromCorner:
		sin, cos := math.Sincos(turned)
		return func(p solid.Point) Place { return Place{p[0]*cos + p[2]*sin, -p[1], p[2]*cos - p[0]*sin} }
	case shape == solid.Molecule, shape == solid.Sheet && v != FromCorner: // a sheet from over it
		return flat
	case v == FromCorner:
		return Turned(about, tilt)
	case v == AlongEdge && len(m.Edges) >= 3:
		return along(m.Edges[0], m.Edges[2])
	}
	return Turned(0, 0)
}

// along looks down an edge with another lying across the page.
func along(across, down [2]solid.Point) func(solid.Point) Place {
	dot := func(a, b solid.Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
	unit := func(a solid.Point) solid.Point {
		long := math.Sqrt(dot(a, a))
		return solid.Point{a[0] / long, a[1] / long, a[2] / long}
	}
	less := func(a, b solid.Point, by float64) solid.Point {
		return solid.Point{a[0] - b[0]*by, a[1] - b[1]*by, a[2] - b[2]*by}
	}
	near := unit(less(down[1], down[0], 1))
	x := less(across[1], across[0], 1)
	x = unit(less(x, near, dot(x, near)))
	up := solid.Point{near[1]*x[2] - near[2]*x[1], near[2]*x[0] - near[0]*x[2], near[0]*x[1] - near[1]*x[0]}
	return func(p solid.Point) Place { return Place{dot(p, x), -dot(p, up), dot(p, near)} }
}

// Look is how an app has its solids drawn: the colour of an element, false for one
// that has none, the colour of a cell's edges and which elements are drawn smaller,
// to tell them from the others; nil for none. Least is the smallest a ball may be, in
// pixels; nothing for a share of the drawing.
type Look struct {
	Colour  func(element string) (color.RGBA, bool)
	Edges   color.RGBA
	Smaller func(element string) bool
	Least   float64
}

const (
	hydrogen = "H"
	smaller  = 0.72 // what a smaller ball is to the others
)

// part is a ball of the drawing or a join of so many lines, nearer or further.
type part struct {
	near  float64
	lines int // none for a ball
	size  float64
	col   color.RGBA
	a, b  Place
}

// Draw draws a structure inside r: the balls all of one size, a share of how far the
// nearest two are apart; those drawn smaller are not. Those of a molecule are as its
// own size asks, its hydrogens smaller, with a line for each time two are joined. It
// answers the elements that have no colour, once for each ball.
func (l Look) Draw(c canvas.Canvas, r image.Rectangle, shape solid.Shape, m solid.Model, v View) (plain []string) {
	const (
		cell, least            = 0.16, 2.5
		join, thinnest, tucked = 0.3, 3, 0.92
		several, spaced        = 0.2, 0.5 // the lines of a double join
		closest                = 7        // from one to the next
	)
	turn := facing(shape, m, v)
	balls, edges := make([]Place, len(m.Balls)), make([][2]Place, len(m.Edges))
	for i, b := range m.Balls {
		balls[i] = turn(b.At)
	}
	for i, e := range m.Edges {
		edges[i] = [2]Place{turn(e[0]), turn(e[1])}
	}
	molecule := m.Orders != nil
	radius, scale, at := l.fitted(r, balls, edges, molecule)
	size := func(element string) float64 {
		if molecule && element == hydrogen || l.Smaller != nil && l.Smaller(element) {
			return radius * smaller
		}
		return radius
	}
	line := func(a, b Place, width float64, col color.RGBA) {
		screens.Strokes(c, col, width, [][2]float64{at(a), at(b)})
	}
	for _, e := range edges {
		line(e[0], e[1], max(least, radius*cell), l.Edges)
	}
	var parts []part
	for i, b := range m.Balls {
		col, ok := l.Colour(b.Element)
		if !ok {
			plain = append(plain, b.Element)
		}
		parts = append(parts, part{near: balls[i][2], size: size(b.Element), col: col, a: balls[i]})
	}
	for i, j := range m.Joins {
		// From the skin of one ball to that of the other.
		a, b := balls[j[0]], balls[j[1]]
		long := apart(a, b)
		skin := func(of int) float64 { return size(m.Balls[of].Element) * tucked / scale / long }
		from, to := skin(j[0]), skin(j[1])
		var c, d Place
		for i := range a {
			c[i], d[i] = a[i]+(b[i]-a[i])*from, b[i]+(a[i]-b[i])*to
		}
		lines := 1
		if molecule {
			lines = m.Orders[i]
		}
		parts = append(parts, part{near: (a[2] + b[2]) / 2, lines: lines, a: c, b: d})
	}
	slices.SortStableFunc(parts, func(a, b part) int { return cmp.Compare(a.near, b.near) })
	for _, p := range parts {
		switch p.lines {
		case 0:
			Ball(c, at(p.a), p.size, p.col)
		case 1:
			line(p.a, p.b, max(thinnest, radius*join), theme.Black)
		default:
			Joins(c, at(p.a), at(p.b), p.lines, max(thinnest, radius*several), max(closest, radius*spaced))
		}
	}
	return plain
}

// fitted is how a drawing fills r: the radius of a ball in pixels, how many a
// picometre takes and where a place comes.
func (l Look) fitted(r image.Rectangle, balls []Place, edges [][2]Place, molecule bool) (radius, scale float64, at func(Place) [2]float64) {
	const rim = 1.2 // left round the balls, in their radii
	all := slices.Clone(balls)
	for _, e := range edges {
		all = append(all, e[0], e[1])
	}
	lo, hi := reach(all)
	w, h := float64(r.Dx()), float64(r.Dy())
	wide, tall := hi[0]-lo[0], hi[1]-lo[1]
	if molecule {
		radius, scale = moleculeSize(wide, tall, w, h)
		return radius, scale, centred(r, lo, hi, scale)
	}
	radius = l.ballSize(balls, min(w/wide, h/tall), min(w, h))
	scale, at = Fit(r, rim*radius, all)
	return radius, scale, at
}

// Fit is how many pixels a unit takes and where a place comes when some places fill r but
// for a margin.
func Fit(r image.Rectangle, margin float64, places []Place) (scale float64, at func(Place) [2]float64) {
	const sides = 2
	lo, hi := reach(places)
	scale = min((float64(r.Dx())-sides*margin)/(hi[0]-lo[0]), (float64(r.Dy())-sides*margin)/(hi[1]-lo[1]))
	return scale, centred(r, lo, hi, scale)
}

// reach is how far places go across and down.
func reach(places []Place) (lo, hi Place) {
	lo, hi = Place{math.Inf(1), math.Inf(1)}, Place{math.Inf(-1), math.Inf(-1)}
	for _, p := range places {
		for i := range 2 {
			lo[i], hi[i] = min(lo[i], p[i]), max(hi[i], p[i])
		}
	}
	return lo, hi
}

func centred(r image.Rectangle, lo, hi Place, scale float64) func(Place) [2]float64 {
	x, y := float64(r.Min.X)+float64(r.Dx())/2, float64(r.Min.Y)+float64(r.Dy())/2
	return func(p Place) [2]float64 {
		return [2]float64{x + (p[0]-(lo[0]+hi[0])/2)*scale, y + (p[1]-(lo[1]+hi[1])/2)*scale}
	}
}

func apart(a, b Place) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// Joins draws a double join or a triple one: lines side by side, apart from one to
// the next.
func Joins(c canvas.Canvas, a, b [2]float64, lines int, wide, apart float64) {
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	if long == 0 { // seen end on
		return
	}
	across := [2]float64{(a[1] - b[1]) / long, (b[0] - a[0]) / long}
	for i := range lines {
		off := (float64(i) - float64(lines-1)/2) * apart
		by := [2]float64{across[0] * off, across[1] * off}
		screens.Strokes(c, theme.Black, wide, [][2]float64{{a[0] + by[0], a[1] + by[1]}, {b[0] + by[0], b[1] + by[1]}})
	}
}

// moleculeSize is the radius of a molecule's balls in pixels with how many a
// picometre takes.
func moleculeSize(wide, tall, w, h float64) (radius, scale float64) {
	const ball, rim, largest = 36, 1.2, 0.13 // picometres; radii left round it; a share of the drawing's side
	scale = min(w/(wide+2*rim*ball), h/(tall+2*rim*ball), largest*min(w, h)/ball)
	return ball * scale, scale
}

// ballSize is a ball's radius in pixels, scale being about how many a picometre
// takes and side the shorter of the drawing's.
func (l Look) ballSize(balls []Place, scale, side float64) float64 {
	const share, smallest, largest = 0.2, 0.032, 0.13
	nearest := math.Inf(1)
	for i, a := range balls {
		for _, b := range balls[:i] {
			nearest = min(nearest, apart(a, b))
		}
	}
	least := l.Least
	if least == 0 {
		least = smallest * side
	}
	return min(max(share*nearest*scale, least), largest*side)
}

// Ball draws an atom with an edge that shows on what is behind it.
func Ball(c canvas.Canvas, at [2]float64, radius float64, col color.RGBA) {
	const edge = 2.5
	round := theme.Black
	if col == theme.Black {
		round = theme.White
	}
	screens.Dot(c, at, radius, edge, col, round)
}
