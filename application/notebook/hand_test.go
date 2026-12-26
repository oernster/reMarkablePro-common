package notebook

import (
	"math"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
)

// Held still, a wavering line becomes a straight one.
func TestHoldingStillStraightens(t *testing.T) {
	t.Parallel()
	_, n := written(t)
	if n.Stirred() || !n.Still().Empty() {
		t.Error("a pen that is up is held still")
	}
	n.Down(at(100, 100), surface.Plain)
	if !n.Stirred() || n.Stirred() || !n.Still().Empty() {
		t.Error("a pen just put down is wrong")
	}
	n.Moved(at(102, 100), surface.Plain)
	if n.Stirred() {
		t.Error("a hand's tremor is a movement")
	}
	n.Moved(at(300, 110), surface.Plain)
	n.Moved(at(500, 100), surface.Plain)
	if box := n.Still(); !n.Stirred() || box.Y1 < 110 {
		t.Errorf("straightened in %v", box)
	}
	n.Moved(at(520, 300), surface.Plain)
	if s, is := n.Drawing(); !is || len(s.Points) != 2 || !n.Still().Empty() {
		t.Errorf("it became %v", s.Points)
	}
	if n.Up(); count(n) != 1 || len(n.Page().Layer().Strokes[0].Points) != 2 {
		t.Error("the straight line is not kept")
	}
	if _, is := n.Drawing(); is || n.Loop() != nil {
		t.Error("something is being drawn with the pen up")
	}
	if !n.Moved(at(1, 1), surface.Plain).Empty() {
		t.Error("a pen that is up changes the page")
	}
}

// selecting is a notebook with a line from (100, 100) to (300, 100), selected.
func selecting(t *testing.T) (*kit, *Notebook, ink.Box) {
	t.Helper()
	k, n := written(t)
	draws(n, at(100, 100), at(300, 100))
	draws(n, at(100, 600), at(300, 600))
	n.with(func(t *Tools) { t.Tool = Selects })
	n.Down(at(50, 50), surface.Plain)
	n.Moved(at(350, 50), surface.Plain)
	if len(n.Loop()) != 2 {
		t.Fatalf("the loop is %v", n.Loop())
	}
	n.Moved(at(350, 150), surface.Plain)
	n.Moved(at(50, 150), surface.Plain)
	n.Up()
	b, any := n.Selected()
	if !any || b.Y1 > 200 {
		t.Fatalf("circling selected %v, %v", b, any)
	}
	return k, n, b
}

func ends(n *Notebook) (a, b ink.Point) {
	p := n.Page().Layer().Strokes[0].Points
	return p[0], p[len(p)-1]
}

func hits(p ink.Point, x, y float64) bool { return math.Abs(p.X-x) < 0.01 && math.Abs(p.Y-y) < 0.01 }

func TestDraggingWhatIsSelected(t *testing.T) {
	t.Parallel()
	_, n, b := selecting(t)
	past := len(n.past)
	if draws(n, at(200, 100), at(203, 100)); len(n.past) != past {
		t.Error("a touch moved it")
	}
	n.Down(at(200, 100), surface.Plain)
	drags := n.Dragging()
	if n.Up(); !drags || n.Dragging() {
		t.Error("it is not dragged just while the pen is down")
	}
	box := draws(n, at(200, 100), at(240, 150), at(250, 400))
	if a, _ := ends(n); !hits(a, 150, 400) || len(n.past) != past+1 || box.Y1 < 400 {
		t.Errorf("moved to %v in %v", a, box)
	}
	n.Undo()
	if _, any := n.Selected(); any {
		t.Error("still selected once undone")
	}
	draws(n, round(50, 50, 350, 150)...)
	wide := b.X1 - b.X0
	draws(n, at(b.X1, b.Y1), at(b.X1+wide, b.Y1))
	if a, z := ends(n); math.Abs((z.X-a.X)-400) > 0.01 {
		t.Errorf("dragged by its corner it goes from %v to %v", a, z)
	}
	n.Undo()
	draws(n, round(50, 50, 350, 150)...)
	c := b.Centre()
	draws(n, at(c.X, b.Y0-TurnerUp), at(c.X+500, c.Y))
	if a, z := ends(n); math.Abs(a.X-z.X) > 0.01 || a.Y >= z.Y {
		t.Errorf("turned a quarter it goes from %v to %v", a, z)
	}
	if n.LayerCan(LayerAdd); count(n) != 2 {
		t.Errorf("%d strokes", count(n))
	}
}

// The Paste button puts a copy in the middle of what shows, the next
// beside it; a tap that slips a little still pastes.
func TestPastingWithoutAim(t *testing.T) {
	t.Parallel()
	_, n, _ := selecting(t)
	view := ink.Box{X1: 1000, Y1: 1000}
	if n.Forget(); !n.Paste(view).Empty() || count(n) != 2 {
		t.Error("nothing copied is pasted")
	}
	n.Cut()
	for i, want := range []float64{500, 500 + pasteBeside} {
		n.Paste(view)
		if b, any := n.Selected(); !any || count(n) != i+2 || !hits(b.Centre(), want, want) {
			t.Errorf("paste %d is at %v of %d", i, b, count(n))
		}
	}
	n.Paste(ink.Box{X1: 100, Y1: 100})
	if b, _ := n.Selected(); !hits(b.Centre(), 50, 50) {
		t.Errorf("with no room beside it a copy is at %v", b)
	}
	draws(n, at(1500, 1500)) // lets go
	was := count(n)
	if draws(n, at(700, 900), at(700+leastLoop-10, 900)); count(n) != was+1 {
		t.Error("a tap that slips does not paste")
	}
	draws(n, at(1500, 1500))
	if draws(n, at(700, 1200), at(700+leastLoop+10, 1200)); count(n) != was+1 {
		t.Error("a loop round nothing pastes")
	}
}

// What is copied can be pasted again and again, in any notebook.
func TestCopyingAndPasting(t *testing.T) {
	t.Parallel()
	k, n, _ := selecting(t)
	n.Cut()
	if _, any := n.Selected(); any || count(n) != 1 || !n.Pastes() {
		t.Fatalf("cut leaves %d", count(n))
	}
	n.AddPage()
	for i, y := range []float64{300, 700} {
		if box := draws(n, at(500, y)); count(n) != i+1 || !box.Has(at(500, y)) {
			t.Errorf("pasted in %v there are %d", box, count(n))
		}
		if b, any := n.Selected(); !any || math.Abs(b.Centre().Y-y) > 0.01 {
			t.Errorf("what is pasted is selected in %v", b)
		}
		if draws(n, at(1500, 1500)); count(n) != i+1 {
			t.Error("a tap beside a selection pastes")
		}
	}
	n.HideLayer(0)
	if box := draws(n, at(500, 900)); box != ink.Whole || n.Page().Layers[0].Hidden {
		t.Error("pasting on a hidden layer does not show it")
	}
	n.Copy()
	if n.Delete(); count(n) != 2 {
		t.Errorf("deleted, %d are left", count(n))
	}
	if other := k.write("Wren"); !other.Pastes() {
		t.Error("another notebook cannot paste it")
	}
	n.Forget()
	if draws(n, at(500, 900)); n.Pastes() || count(n) != 2 {
		t.Error("what was forgotten is pasted")
	}
}
