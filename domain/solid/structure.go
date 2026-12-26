package solid

import (
	"math"

	"remarkablepro-common/domain/figures"
)

// Shape is what repeats: a cell with square corners, one on a rhombus, a sheet
// one atom thick or a single molecule; Undrawn is a structure that was not checked.
// What is kept has its number.
type Shape int

const (
	Undrawn Shape = iota
	Cubic
	Hexagonal
	Tetragonal
	Sheet
	Molecule
	Shapes
)

// Structure is where the atoms are by the name of a shape. The edges are in
// picometres; C is nothing where all are alike. Times is how many cells are drawn
// each way. Joined says that neighbours are drawn joined, as they are not in a
// metal.
type Structure struct {
	Shape  Shape
	Name   string // such as cubic
	A, C   figures.Decimal
	Atoms  []Atom
	Times  [ways]int
	Joined bool
	// Note is the temperature or the limits of the drawing; By who found it.
	Note, By string
}

// Cell is a structure's cell with all its edges and angles written out.
func (s *Structure) Cell() Cell {
	c := Cell{Edges: [ways]figures.Decimal{s.A, s.A, s.C}, Angles: [ways]figures.Decimal{right, right, right}, Atoms: s.Atoms, Times: s.Times}
	switch s.Shape {
	case Cubic:
		c.Edges[2] = s.A
	case Hexagonal:
		c.Angles[2] = wide
	}
	return c
}

// place is where parts of the edges lie, to the last digit: a cosine worked out would
// put atoms of one layer a hair before one another.
func (s *Structure) place(at [ways]float64) Point {
	a, c := s.A.Float(), s.C.Float()
	switch s.Shape {
	case Cubic:
		return Point{at[0] * a, at[1] * a, at[2] * a}
	case Tetragonal:
		return Point{at[0] * a, at[1] * a, at[2] * c}
	}
	// The second edge is at 120 degrees to the first.
	return Point{(at[0] - at[1]/2) * a, at[1] * a * math.Sqrt(3) / 2, at[2] * c}
}

// Model lays the atoms out: those of the cells with the ones on their faces.
func (s *Structure) Model() (m Model) {
	switch s.Shape {
	case Undrawn:
		return m
	case Molecule:
		m.Balls = football(s.Atoms[0].Element, s.A.Float())
	case Sheet:
		m.Balls = ringed(s.sheet())
	default:
		m = placer(s.place).laid(s.Atoms, s.Times, 0)
	}
	if s.Joined {
		m.Joins = neighbours(m.Balls)
	}
	return m
}

// Around is what an atom of a sheet or a molecule has about it. Those at the rim
// of a sheet lack some, so the most that one has is what each has.
func (s *Structure) Around() Around {
	m, out := s.Model(), nobody()
	n, near, far, most := make([]int, len(m.Balls)), math.Inf(1), 0.0, 0
	for _, j := range m.Joins {
		long := Apart(m.Balls[j[0]].At, m.Balls[j[1]].At)
		near, far = min(near, long), max(far, long)
		for _, i := range j {
			n[i]++
			most = max(most, n[i])
		}
	}
	out.take(most, near, far)
	return out
}

// sheet is a piece of the sheet about as wide and as deep as Times says, in
// edges, with whole rings along it.
func (s *Structure) sheet() (out []Ball) {
	const about = 2 // sides of the middle
	wide, deep := s.A.Float()*float64(s.Times[0])/about, s.A.Float()*float64(s.Times[1])/about
	reach := s.Times[0] + s.Times[1]
	for _, atom := range s.Atoms {
		for i := -reach; i <= reach; i++ {
			for j := -reach; j <= reach; j++ {
				p := s.place([ways]float64{atom.At[0] + float64(i), atom.At[1] + float64(j), 0})
				if math.Abs(p[0]) <= wide && math.Abs(p[1]) <= deep {
					out = append(out, Ball{atom.Element, p})
				}
			}
		}
	}
	return out
}

// ringed leaves out the atoms that are in no ring: those joined to fewer than two
// others, until none is.
func ringed(balls []Ball) []Ball {
	for {
		joins := make([]int, len(balls))
		for _, j := range neighbours(balls) {
			joins[j[0]]++
			joins[j[1]]++
		}
		var kept []Ball
		for i, b := range balls {
			if joins[i] > 1 {
				kept = append(kept, b)
			}
		}
		if len(kept) == len(balls) {
			return balls
		}
		balls = kept
	}
}

// football is the sixty corners of the twenty hexagons and twelve pentagons,
// with a neighbour at the distance given.
func football(element string, apart float64) (out []Ball) {
	const signs, turns = 8, 3
	golden := (1 + math.Sqrt(5)) / 2
	for _, base := range [][ways]float64{{0, 1, 3 * golden}, {1, 2 + golden, 2 * golden}, {golden, 2, 2*golden + 1}} {
		for sign := range signs {
			if base[0] == 0 && sign&1 == 1 {
				continue // nothing has no other sign
			}
			var p Point
			for i, v := range base {
				if sign>>i&1 == 1 {
					v = -v
				}
				p[i] = v * apart / 2 // these corners are 2 apart
			}
			for turn := range turns {
				out = append(out, Ball{element, Point{p[turn], p[(turn+1)%turns], p[(turn+2)%turns]}})
			}
		}
	}
	return out
}
