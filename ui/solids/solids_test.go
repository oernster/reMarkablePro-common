package solids

import (
	"image"
	"image/color"
	"math"
	"testing"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

const side = 300

var look = Look{Edges: theme.Idle, Colour: func(element string) (color.RGBA, bool) {
	c, ok := map[string]color.RGBA{"C": theme.Black, "O": theme.Red, "H": theme.White}[element]
	return c, ok
}}

func whole(a, b, c int64) [3]figures.Decimal {
	return [3]figures.Decimal{{Digits: a}, {Digits: b}, {Digits: c}}
}

func leaning() *solid.Cell {
	return &solid.Cell{Edges: whole(400, 500, 600), Angles: whole(90, 110, 90), Times: [3]int{1, 1, 1}, Atoms: []solid.Atom{{Element: "O"}}}
}

func painted(t *testing.T, l Look, shape solid.Shape, m solid.Model, v View) (count map[color.RGBA]int, plain []string) {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	c, r := canvas.NewWhite(fonts, side, side), image.Rect(20, 30, side-20, side-40)
	plain = l.Draw(c, r, shape, m, v)
	count = map[color.RGBA]int{}
	for y := range side {
		for x := range side {
			p := c.Img.RGBAAt(x, y)
			count[p]++
			if p != theme.White && !image.Pt(x, y).In(r) {
				t.Fatalf("it draws at %d, %d, outside its place", x, y)
			}
		}
	}
	return count, plain
}

// Looked at along its third edge a cell's front face lies on its back one, whatever
// its angles; from square on a leaning cell's do not.
func TestAlongAnEdge(t *testing.T) {
	t.Parallel()
	m := leaning().Model(nil)
	off := func(v View) float64 {
		turn := facing(solid.Undrawn, m, v)
		a, b := turn(m.Edges[2][0]), turn(m.Edges[2][1])
		return math.Hypot(a[0]-b[0], a[1]-b[1])
	}
	if got := off(AlongEdge); got > 1e-6 {
		t.Errorf("the edge is %v long on the page", got)
	}
	if got := off(SquareOn); got < 1 {
		t.Errorf("square on it is %v long", got)
	}
	turn := facing(solid.Undrawn, m, AlongEdge)
	if a, b := turn(m.Edges[0][0]), turn(m.Edges[0][1]); b[0] <= a[0] || math.Abs(a[1]-b[1]) > 1e-6 {
		t.Errorf("the first edge goes from %v to %v", a, b)
	}
}

// Every view of every shape stays in its place, in the colours the app gives; an
// element with none is told.
func TestEveryViewIsDrawnInItsPlace(t *testing.T) {
	t.Parallel()
	cell := leaning()
	cell.Atoms = append(cell.Atoms, solid.Atom{Element: "Zz", At: [3]float64{.5, .5, .5}})
	ring := solid.Structure{Shape: solid.Sheet, A: figures.Decimal{Digits: 246}, Atoms: []solid.Atom{{Element: "C"}, {Element: "C", At: [3]float64{1. / 3, 2. / 3, 0}}}, Times: [3]int{4, 4, 1}, Joined: true}
	acid := solid.Model{Balls: []solid.Ball{{Element: "C"}, {Element: "O", At: solid.Point{120, 0, 0}}, {Element: "H", At: solid.Point{-110, 30, 10}}, {Element: "C", At: solid.Point{0, 0, -120}}},
		Joins: [][2]int{{0, 1}, {0, 2}, {0, 3}}, Orders: []int{2, 1, 3}}
	for _, v := range []View{FromCorner, SquareOn, AlongEdge} {
		got, plain := painted(t, look, solid.Undrawn, cell.Model([]solid.Pair{{A: "O", B: "Zz", Within: 500}}), v)
		if got[theme.Red] == 0 || got[theme.Black] == 0 || got[theme.Idle] == 0 || len(plain) != 1 || plain[0] != "Zz" {
			t.Errorf("view %d of a cell has %d red, %d black, %d grey and no colour for %v", v, got[theme.Red], got[theme.Black], got[theme.Idle], plain)
		}
		if got, _ := painted(t, look, solid.Sheet, ring.Model(), v); got[theme.Black] == 0 {
			t.Errorf("view %d of a sheet is empty", v)
		}
		if got, plain := painted(t, look, solid.Molecule, acid, v); got[theme.Red] == 0 || got[theme.Black] == 0 || plain != nil {
			t.Errorf("view %d of a molecule has %d red, %d black, %v", v, got[theme.Red], got[theme.Black], plain)
		}
	}
}

// An element drawn smaller covers less of the page.
func TestASmallerBall(t *testing.T) {
	t.Parallel()
	m := leaning().Model(nil)
	full, _ := painted(t, look, solid.Undrawn, m, FromCorner)
	small := look
	small.Smaller = func(element string) bool { return element == "O" }
	less, _ := painted(t, small, solid.Undrawn, m, FromCorner)
	if share := float64(less[theme.Red]) / float64(full[theme.Red]); share > smaller*smaller+.1 || share < smaller*smaller-.1 {
		t.Errorf("a smaller ball covers %.2f of the page the others do", share)
	}
	large := look
	large.Least = 30
	if more, _ := painted(t, large, solid.Undrawn, m, FromCorner); more[theme.Red] <= full[theme.Red] {
		t.Errorf("balls of at least %v pixels cover %d, the usual %d", large.Least, more[theme.Red], full[theme.Red])
	}
}
