package solid

import (
	"math"
	"testing"

	"remarkablepro-common/domain/figures"
)

func whole(a, b, c int64) [3]figures.Decimal {
	return [3]figures.Decimal{{Digits: a}, {Digits: b}, {Digits: c}}
}

func near(a, b, off float64) bool { return math.Abs(a-b) <= off }

// salt is a cube with an atom at each corner and another in the middle.
func salt() *Cell {
	return &Cell{Edges: whole(400, 400, 400), Angles: whole(90, 90, 90), Times: [3]int{1, 1, 1},
		Atoms: []Atom{{Element: "Cs"}, {Element: "Cl", At: [3]float64{.5, .5, .5}}}}
}

// A cell of any shape is laid out as it is: its volume, its box and the atoms on its
// faces, which are drawn on both sides.
func TestACellOfAnyShape(t *testing.T) {
	t.Parallel()
	c := salt()
	c.Edges, c.Angles = whole(300, 400, 500), whole(80, 95, 110)
	cos := func(degrees float64) float64 { return math.Cos(degrees * math.Pi / 180) }
	x, y, z := cos(80), cos(95), cos(110)
	if want := 300 * 400 * 500 * math.Sqrt(1-x*x-y*y-z*z+2*x*y*z); !near(c.Volume()/want, 1, 1e-9) {
		t.Errorf("it holds %v, not %v", c.Volume(), want)
	}
	m := c.Model([]Pair{{A: "Cl", B: "Cs", Within: 360}})
	if len(m.Balls) != 9 || len(m.Edges) != 12 {
		t.Errorf("%d atoms and %d edges", len(m.Balls), len(m.Edges))
	}
	for i, long := range []float64{300, 400, 500} { // the three that meet at the first corner
		if e := m.Edges[i]; e[0] != (Point{}) || !near(Apart(e[0], e[1]), long, 1e-6) {
			t.Errorf("edge %d goes from %v to %v", i, e[0], e[1])
		}
	}
	for _, j := range m.Joins {
		if a, b := m.Balls[j[0]].Element, m.Balls[j[1]].Element; a == b {
			t.Errorf("%s is joined to %s", a, b)
		}
	}
	if len(m.Joins) == 0 {
		t.Error("nothing is joined")
	}
}

// The neighbours of an atom are those a pair joins to it; with no pair, as in a
// metal, those hardly farther than the nearest. An element not there has none.
func TestNeighbours(t *testing.T) {
	t.Parallel()
	c := salt()
	c.Times = [3]int{2, 1, 1}
	pairs := []Pair{{A: "Cs", B: "Cl", Within: 350}}
	if m := c.Model(pairs); len(m.Balls) != 14 || len(m.Joins) != 16 {
		t.Errorf("two cells have %d atoms and %d joins", len(m.Balls), len(m.Joins))
	}
	if m := c.Model(nil); len(m.Joins) != 0 {
		t.Errorf("a metal has %d joins drawn", len(m.Joins))
	}
	half := 200 * math.Sqrt(3)
	for name, of := range map[string][]Pair{"salt": pairs, "a metal": nil} {
		got := c.Around("Cl", of)
		if got.Fewest != 8 || got.Most != 8 || !near(got.Nearest, half, 1e-6) || !near(got.Farthest, half, 1e-6) {
			t.Errorf("%s has %+v", name, got)
		}
	}
	if got := c.Around("Fe", pairs); got.Most != 0 {
		t.Errorf("iron has %+v", got)
	}
}

// A layer that is not quite flat keeps its atoms on both sides of the box.
func TestAtomsAHairPastTheFace(t *testing.T) {
	t.Parallel()
	c := salt()
	c.Atoms = []Atom{{Element: "C", At: [3]float64{0, 0, .004}}}
	if n := len(c.Model(nil).Balls); n != 4 {
		t.Errorf("%d atoms with no slack, not 4", n)
	}
	c.Beyond = .006
	if n := len(c.Model(nil).Balls); n != 8 {
		t.Errorf("%d atoms with some, not 8", n)
	}
}

// Salt's own cell weighs what salt does; a place half full weighs half.
func TestDensity(t *testing.T) {
	t.Parallel()
	c := &Cell{Edges: [3]figures.Decimal{{Digits: 56402, Places: 2}, {Digits: 56402, Places: 2}, {Digits: 56402, Places: 2}}, Angles: whole(90, 90, 90)}
	for range 4 {
		c.Atoms = append(c.Atoms, Atom{Element: "Na"}, Atom{Element: "Cl"})
	}
	weights := map[string]float64{"Na": 22.98977, "Cl": 35.4515}
	weigh := func(element string) float64 { return weights[element] }
	full := c.Density(weigh)
	if !near(full, 2163, 2) {
		t.Errorf("salt weighs %v kg/m³", full)
	}
	for i := range c.Atoms {
		c.Atoms[i].Part = .5
	}
	if got := c.Density(weigh); !near(got, full/2, 1e-6) {
		t.Errorf("half of it weighs %v, not %v", got, full/2)
	}
	for v, want := range map[float64]bool{98.6: true, 98.4: false, 105: true, 111.6: true, 111.7: false} {
		if Agrees(v, 100, 110, .015) != want {
			t.Errorf("%v agrees with 100 to 110: %v", v, !want)
		}
	}
}

// Each shape of cell is told from its edges and its angles.
func TestTheSystemOfACell(t *testing.T) {
	t.Parallel()
	for want, of := range map[string][6]int64{
		CubicCell: {5, 5, 5, 90, 90, 90}, HexagonalCell: {5, 5, 9, 90, 90, 120}, TetragonalCell: {5, 5, 9, 90, 90, 90}, OrthorhombicCell: {5, 6, 9, 90, 90, 90},
		RhombohedralCell: {5, 5, 5, 75, 75, 75}, MonoclinicCell: {5, 6, 9, 90, 105, 90}, TriclinicCell: {5, 6, 9, 91, 95, 100},
	} {
		c := &Cell{Edges: whole(of[0], of[1], of[2]), Angles: whole(of[3], of[4], of[5])}
		if got := c.System(); got != want {
			t.Errorf("%v is %s, not %s", of, got, want)
		}
	}
}

// Each shape has the atoms, the edges and the neighbours its kind has, as far apart
// as its edges put them.
func TestTheStructures(t *testing.T) {
	t.Parallel()
	third := [][3]float64{{0, 0, 0}, {1. / 3, 2. / 3, 0}}
	carbon := func(at [][3]float64) (out []Atom) {
		for _, p := range at {
			out = append(out, Atom{Element: "C", At: p})
		}
		return out
	}
	for name, of := range map[string]struct {
		s                  Structure
		balls, edges, most int
		length             float64
	}{
		"a cube":       {Structure{Shape: Cubic, A: figures.Decimal{Digits: 300}, Atoms: carbon([][3]float64{{0, 0, 0}, {.5, .5, .5}}), Times: [3]int{1, 1, 1}, Joined: true}, 9, 12, 8, 150 * math.Sqrt(3)},
		"a metal":      {Structure{Shape: Tetragonal, A: figures.Decimal{Digits: 300}, C: figures.Decimal{Digits: 500}, Atoms: carbon([][3]float64{{0, 0, 0}}), Times: [3]int{1, 1, 1}}, 8, 12, 0, 0},
		"on a rhombus": {Structure{Shape: Hexagonal, A: figures.Decimal{Digits: 246}, C: figures.Decimal{Digits: 670}, Atoms: carbon(third), Times: [3]int{3, 3, 1}, Joined: true}, 50, 12, 3, 246 / math.Sqrt(3)},
		"a sheet":      {Structure{Shape: Sheet, A: figures.Decimal{Digits: 246}, Atoms: carbon(third), Times: [3]int{4, 4, 1}, Joined: true}, 0, 0, 3, 246 / math.Sqrt(3)},
		"a football":   {Structure{Shape: Molecule, A: figures.Decimal{Digits: 140}, Atoms: carbon(third[:1]), Joined: true}, 60, 0, 3, 140},
		"undrawn":      {Structure{}, 0, 0, 0, 0},
	} {
		m, around := of.s.Model(), of.s.Around()
		if of.balls > 0 && len(m.Balls) != of.balls || of.balls == 0 && of.length == 0 && len(m.Balls) > 0 || len(m.Edges) != of.edges {
			t.Errorf("%s has %d atoms and %d edges", name, len(m.Balls), len(m.Edges))
		}
		if around.Most != of.most || of.most > 0 && !near(around.Nearest, of.length, .01) {
			t.Errorf("%s has %+v, not %d at %v", name, around, of.most, of.length)
		}
		if c := of.s.Cell(); of.edges > 0 {
			for i, b := range c.Model(nil).Balls {
				if Apart(b.At, m.Balls[i].At) > 1e-6 {
					t.Errorf("%s: its cell written out puts atom %d at %v, not %v", name, i, b.At, m.Balls[i].At)
				}
			}
		}
	}
}
