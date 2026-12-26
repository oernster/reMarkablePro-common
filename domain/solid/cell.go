package solid

import (
	"math"

	"remarkablepro-common/domain/figures"
)

// ways is how many edges meet at a corner of a cell.
const ways = 3

// The angles of a cell that its shape sets, in degrees.
var (
	right = figures.Decimal{Digits: 90}
	wide  = figures.Decimal{Digits: 120}
)

// Pair is two elements whose atoms are joined when they are no farther apart
// than Within, in picometres.
type Pair struct {
	A, B   string
	Within float64
}

// Cell is a box of any shape that repeats: its edges in picometres, the angles
// between them in degrees (that of the second and third edge first) and where
// its atoms are, in parts of an edge. Times is how many of them are drawn each
// way. Beyond is how far past the last face, in parts of an edge, an atom is
// still drawn with those on it, for a crystal whose layers are not quite flat.
type Cell struct {
	Edges, Angles [ways]figures.Decimal
	Atoms         []Atom
	Times         [ways]int
	Beyond        float64 `json:",omitempty"`
}

// Place is a place of the cell in picometres: the first edge along the first
// direction, the second in the plane of the first two.
func (c *Cell) Place(at [ways]float64) Point {
	const half = 180
	var edge, cos [ways]float64
	for i := range edge {
		edge[i], cos[i] = c.Edges[i].Float(), math.Cos(c.Angles[i].Float()*math.Pi/half)
	}
	sin := math.Sqrt(1 - cos[2]*cos[2])
	aside := (cos[0] - cos[1]*cos[2]) / sin
	return Point{
		at[0]*edge[0] + at[1]*edge[1]*cos[2] + at[2]*edge[2]*cos[1],
		at[1]*edge[1]*sin + at[2]*edge[2]*aside,
		at[2] * edge[2] * math.Sqrt(1-cos[1]*cos[1]-aside*aside),
	}
}

// Volume is that of one cell, in cubic picometres.
func (c *Cell) Volume() float64 {
	a, b, up := c.Place([ways]float64{1, 0, 0}), c.Place([ways]float64{0, 1, 0}), c.Place([ways]float64{0, 0, 1})
	return a[0] * b[1] * up[2]
}

// Density is what a cell weighs for its size, in kg/m³. weight is an element's
// atomic weight. A place filled in part weighs that part.
func (c *Cell) Density(weight func(element string) float64) float64 {
	const (
		dalton = 1.66053906660e-27 // kg, CODATA 2018
		pm     = 1e-12             // metres
	)
	total := 0.0
	for _, a := range c.Atoms {
		total += weight(a.Element) * a.Fills()
	}
	return total * dalton / (c.Volume() * pm * pm * pm)
}

// Agrees says that a figure is no more than some part of it outside a range.
func Agrees(v, least, most, off float64) bool { return v >= least*(1-off) && v <= most*(1+off) }

// placer is where parts of the edges of a cell lie.
type placer func(at [ways]float64) Point

// laid is the atoms of so many cells each way with their box, none of them joined.
// Those on the faces of the box are drawn on both sides of it; so are those within beyond.
func (place placer) laid(atoms []Atom, times [ways]int, beyond float64) (m Model) {
	m.Edges = place.box(times)
	beyond = max(tiny, beyond)
	for _, a := range atoms {
		for i := range times[0] + 1 {
			for j := range times[1] + 1 {
				for k := range times[2] + 1 {
					at := [ways]float64{a.At[0] + float64(i), a.At[1] + float64(j), a.At[2] + float64(k)}
					if at[0] <= float64(times[0])+beyond && at[1] <= float64(times[1])+beyond && at[2] <= float64(times[2])+beyond {
						m.Balls = append(m.Balls, Ball{a.Element, place(at)})
					}
				}
			}
		}
	}
	return m
}

// box is the twelve edges round so many cells, the first three those that meet
// at the corner the places are counted from.
func (place placer) box(times [ways]int) (out [][2]Point) {
	const corners = 1 << ways
	corner := func(n int) Point {
		var at [ways]float64
		for w := range ways {
			if n>>w&1 == 1 {
				at[w] = float64(times[w])
			}
		}
		return place(at)
	}
	for n := range corners {
		for w := range ways {
			if n>>w&1 == 0 {
				out = append(out, [2]Point{corner(n), corner(n | 1<<w)})
			}
		}
	}
	return out
}

// Model is what is drawn of the cells: their atoms, joined where a pair says so.
func (c *Cell) Model(pairs []Pair) Model {
	m := placer(c.Place).laid(c.Atoms, c.Times, c.Beyond)
	if len(pairs) > 0 {
		m.Joins = joined(m.Balls, within(pairs))
	}
	return m
}

// within is the rule that two balls are joined by one of the pairs.
func within(pairs []Pair) func(a, b Ball) bool {
	return func(a, b Ball) bool {
		for _, p := range pairs {
			if p.A == a.Element && p.B == b.Element || p.A == b.Element && p.B == a.Element {
				far := Apart(a.At, b.At)
				return far <= p.Within && far > tiny
			}
		}
		return false
	}
}

// Around is what an atom of an element has about it: the fewest neighbours and the
// most, the nearest and the farthest of them in picometres.
type Around struct {
	Fewest, Most      int
	Nearest, Farthest float64
}

func nobody() Around { return Around{Fewest: math.MaxInt, Nearest: math.Inf(1)} }

func (a *Around) take(n int, near, far float64) {
	a.Fewest, a.Most = min(a.Fewest, n), max(a.Most, n)
	a.Nearest, a.Farthest = min(a.Nearest, near), max(a.Farthest, far)
}

// Around counts the neighbours of every atom of an element in the whole crystal:
// those a pair joins to it. Where there is no pair, as in a metal, they are those
// hardly farther than the nearest.
func (c *Cell) Around(element string, pairs []Pair) Around {
	out, all, rule := nobody(), c.round(), within(pairs)
	for _, a := range c.Atoms {
		if a.Element != element {
			continue
		}
		at, near := Ball{a.Element, c.Place(a.At)}, math.Inf(1)
		var long []float64
		for _, b := range all {
			if l := Apart(at.At, b.At); l > tiny && (len(pairs) == 0 || rule(at, b)) {
				long, near = append(long, l), min(near, l)
			}
		}
		n, far := 0, 0.0
		for _, l := range long {
			if len(pairs) > 0 || l <= near*hardly {
				n++
				far = max(far, l)
			}
		}
		out.take(n, near, far)
	}
	return out
}

// round is the atoms of the cell and of the cells about it.
func (c *Cell) round() (out []Ball) {
	const reach = 2 // cells each way
	for _, a := range c.Atoms {
		for i := -reach; i <= reach; i++ {
			for j := -reach; j <= reach; j++ {
				for k := -reach; k <= reach; k++ {
					out = append(out, Ball{a.Element, c.Place([ways]float64{a.At[0] + float64(i), a.At[1] + float64(j), a.At[2] + float64(k)})})
				}
			}
		}
	}
	return out
}

// The systems a cell's edges and angles can be of. A trigonal crystal's cell is
// hexagonal unless it is a rhombohedron.
const (
	CubicCell        = "cubic"
	HexagonalCell    = "hexagonal"
	RhombohedralCell = "rhombohedral"
	TetragonalCell   = "tetragonal"
	OrthorhombicCell = "orthorhombic"
	MonoclinicCell   = "monoclinic"
	TriclinicCell    = "triclinic"
)

// System is the highest system the edges and the angles of a cell allow.
func (c *Cell) System() string {
	const hair = 1e-3 // how alike two figures are, in parts of one
	alike := func(a, b figures.Decimal) bool { return math.Abs(a.Float()-b.Float()) < hair*b.Float() }
	var square [ways]bool
	upright := 0
	for i, angle := range c.Angles {
		if square[i] = alike(angle, right); square[i] {
			upright++
		}
	}
	first, rest := alike(c.Edges[0], c.Edges[1]), alike(c.Edges[1], c.Edges[2])
	switch {
	case square[0] && square[1] && first && alike(c.Angles[2], wide):
		return HexagonalCell
	case upright == ways && first && rest:
		return CubicCell
	case upright == ways && first:
		return TetragonalCell
	case upright == ways:
		return OrthorhombicCell
	case first && rest && alike(c.Angles[0], c.Angles[1]) && alike(c.Angles[1], c.Angles[2]):
		return RhombohedralCell
	case upright == ways-1:
		return MonoclinicCell
	}
	return TriclinicCell
}
