package leaves_test

import (
	"testing"

	. "remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/testkit/leafkit/sample"
)

// What is written in a box of a page goes to the book under the name of the box. Find leaves the reader's own
// things out; their notes are found again all the same.
func TestWritingOnAPage(t *testing.T) {
	t.Parallel()
	store := &ledger.Store{All: ledger.Full()}
	d := leafkit.Desk(ledger.Open(store, &ledger.Copies{}), &testkit.Kept[dials.Set]{})
	if d.Penned() {
		t.Error("the front page has a box")
	}
	d.Do(To(At(ledger.Mine, ledger.Tasting, "2")))
	of, _ := d.Leaf()
	pens := of.Pens()
	if !d.Penned() || len(pens) != 3 {
		t.Fatalf("the page has the boxes %+v", pens)
	}
	d.Writes(pens[1].Slot, ink.Words{Typed: "sour"})
	if says := d.KeepWords(); says || store.All[2].Words["taste"].Typed != "sour" {
		t.Errorf("kept is %+v; it says so: %t", store.All, says)
	}
	d.Do(Write(func() Link { return At(ledger.Mine, "", "") }))
	if d.Page().View != "" {
		t.Errorf("writing leads to %+v", d.Page())
	}
	if len(d.Things()) != 0 {
		t.Errorf("Find has %+v", d.Things())
	}
}

// A page has its boxes wherever they stand in it.
func TestTheBoxesOfAPage(t *testing.T) {
	t.Parallel()
	box := func(slot string) Block { return Pen{Slot: slot} }
	split := Split{Parts: []Column{{Blocks: []Block{box("b")}}, {Blocks: []Block{Note{}}}}}
	for what, of := range map[string]Leaf{"wide": {Wide: []Column{{Blocks: []Block{box("a"), split}}}}, "tall": {Tall: []Block{box("a"), split}}} {
		if got := of.Pens(); len(got) != 2 || got[0].Slot != "a" || got[1].Slot != "b" {
			t.Errorf("%s: %+v", what, got)
		}
	}
}

// A book nobody writes in has no boxes, takes no words and has none to keep.
func TestABookNobodyWritesIn(t *testing.T) {
	t.Parallel()
	d := leafkit.Desk(sample.Book{}, &testkit.Kept[dials.Set]{})
	d.Writes("1/name", ink.Words{Typed: "x"})
	if d.Penned() || d.KeepWords() {
		t.Error("it is written in")
	}
}

// A rating fills as many discs; a cell says whether it has anything.
func TestARating(t *testing.T) {
	t.Parallel()
	var full int
	for _, m := range Rated(10, 10, 5, 12, 3, 5) {
		if m.(Disc).Fill.Hue == Orange {
			full++
		}
	}
	if full != 3 {
		t.Errorf("%d discs are filled", full)
	}
	if (Cell{Most: 5}).Has() || !(Cell{Rating: 1}).Has() || !(Cell{Words: ink.Words{Typed: "x"}}).Has() {
		t.Error("what is written down is told wrongly")
	}
}

// Handwriting moves with the drawing it is in.
func TestHandwritingInADrawing(t *testing.T) {
	t.Parallel()
	if got := Shifted([]Mark{Hand{X: 1, Y: 2}}, 10, 20)[0].(Hand); got.X != 11 || got.Y != 22 {
		t.Errorf("it is at %v, %v", got.X, got.Y)
	}
}

// What is written on a slip stays on it, however long.
func TestASlip(t *testing.T) {
	t.Parallel()
	const wide, high = 300, 160
	marks := Slip("a clean snap", "warm and very smooth and long")(Room{W: wide, H: high})
	red := 0
	for _, m := range marks {
		of := m.(Poly)
		if of.Ink == Red {
			red++
		}
		for _, p := range of.At {
			if p[0] < 0 || p[0] > wide || p[1] < 0 || p[1] > high {
				t.Fatalf("%v is off the slip", p)
			}
		}
	}
	if red == 0 || red == len(marks) {
		t.Errorf("%d of %d marks are red", red, len(marks))
	}
}
