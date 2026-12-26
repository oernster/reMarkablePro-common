package notebook

import (
	"errors"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
)

const robin = "Robin"

var errFull = errors.New("no space left")

// kit is a kit over notebooks kept in memory; left are the tools it was told to
// keep.
type kit struct {
	*Kit
	books testkit.Notebooks[string]
	left  *Tools
	log   testkit.Log
}

func newKit() *kit {
	k := &kit{}
	k.start()
	return k
}

// start is the app started again.
func (k *kit) start() { k.Kit = NewKit(k.left, func(t Tools) { k.left = &t }, &k.log) }

func (k *kit) write(name string) *Notebook {
	return k.Open(name, Place{
		Read:  func() (ink.Book, error) { return k.books.Read(name) },
		Write: func(b ink.Book) error { return k.books.Write(name, b) },
	})
}

func written(*testing.T) (*kit, *Notebook) {
	k := newKit()
	return k, k.write(robin)
}

func at(x, y float64) ink.Point { return ink.Point{X: x, Y: y} }

// draws draws the pen through places; it answers where the page changed.
func draws(n *Notebook, through ...ink.Point) (box ink.Box) {
	box = n.Down(through[0], surface.Plain)
	for _, p := range through[1:] {
		box = box.With(n.Moved(p, surface.Plain))
	}
	return box.With(n.Up())
}

func count(n *Notebook) int { return len(n.Page().Layer().Strokes) }

func (n *Notebook) with(change func(*Tools)) {
	t := n.Tools()
	change(&t)
	n.Take(t)
}

func round(x0, y0, x1, y1 float64) []ink.Point {
	return []ink.Point{at(x0, y0), at(x1, y0), at(x1, y1), at(x0, y1), at(x0, y0)}
}

// Its pages are there again.
func TestWritingIsKept(t *testing.T) {
	t.Parallel()
	k, n := written(t)
	if n.Title != robin || n.Where() != "Page 1 of 1" || n.Unsaved() {
		t.Fatalf("opened %q, %q", n.Title, n.Where())
	}
	box := draws(n, at(100, 100), at(200, 100), at(200.5, 100))
	if count(n) != 1 || box.Empty() || !n.Unsaved() || len(n.Page().Layer().Strokes[0].Points) != 2 {
		t.Fatalf("%d strokes, changed in %v", count(n), box)
	}
	save := n.Saving()
	draws(n, at(100, 300), at(200, 300))
	if n.Saved(save()) || !n.Unsaved() {
		t.Error("ink written while saving is taken for saved")
	}
	if n.Saved(n.Saving()()) || n.Unsaved() {
		t.Error("it is not saved")
	}
	k.start()
	if again := k.write(robin); count(again) != 2 {
		t.Errorf("%d strokes when opened again", count(again))
	}
}

func TestANotebookThatCannotBeKept(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.books.Set(errFull, errFull, nil)
	n := k.write(robin)
	if n.Note() != NotRead || n.Pages() != 1 || !k.log.Says("reading a notebook") {
		t.Errorf("an unreadable notebook says %q", n.Note())
	}
	draws(n, at(100, 100), at(200, 100))
	if !n.Saved(n.Saving()()) || n.Note() != NotKept || !n.Unsaved() || n.Saved(n.Saving()()) {
		t.Errorf("a full disk says %q", n.Note())
	}
	k.books.Set(nil, nil, nil)
	if !n.Saved(n.Saving()()) || n.Note() != "" || n.Unsaved() {
		t.Errorf("once there is room it says %q", n.Note())
	}
}

// The pens are as they were left; bad ones are not believed.
func TestTheToolsAreKept(t *testing.T) {
	t.Parallel()
	k, n := written(t)
	if n.Take(n.Tools()); k.left != nil {
		t.Error("the same tools were kept again")
	}
	n.Take(n.Tools().WithPen(ink.Paintbrush).WithThickness(ink.Thick).WithHue(ink.Red))
	if p, w, h := n.Tools().Draws(); p != ink.Paintbrush || w != ink.Thick || h != ink.Red {
		t.Errorf("writes with %d, %d, %d", p, w, h)
	}
	n.Take(n.Tools().WithPen(ink.Highlighter).WithThickness(ink.Thin).WithHue(ink.Cyan))
	if p, w, h := n.Tools().Draws(); p != ink.Highlighter || w != ink.Thin || h != ink.Cyan {
		t.Errorf("highlights with %d, %d, %d", p, w, h)
	}
	k.start()
	if got := k.Tools(); got.Pen != ink.Paintbrush || got.HighlighterHue != ink.Cyan || got.Hue != ink.Red {
		t.Errorf("opened again the tools are %+v", got)
	}
	k.left.Pen = ink.Highlighter
	if k.start(); k.Tools() != firstTools {
		t.Errorf("tools there are none of became %+v", k.Tools())
	}
}

// A drag of the rubber is one change; the pen's other end rubs too.
func TestTheEraser(t *testing.T) {
	t.Parallel()
	_, n := written(t)
	for _, y := range []float64{100, 200, 300} {
		draws(n, at(100, y), at(200, y))
	}
	n.with(func(t *Tools) { t.Tool = Rubs })
	if box := draws(n, at(150, 90), at(150, 210)); count(n) != 5 || box.Empty() {
		t.Fatalf("%d pieces are left", count(n))
	}
	if n.Undo(); count(n) != 3 {
		t.Errorf("undone at once there are %d strokes", count(n))
	}
	past := len(n.past)
	if draws(n, at(900, 900), at(950, 900)); len(n.past) != past {
		t.Error("rubbing clean paper is a change")
	}
	n.Down(at(900, 900), surface.Plain)
	moved, lifted := n.Moved(at(950, 900), surface.Plain), n.Up()
	for _, box := range []ink.Box{moved, lifted} {
		if !box.Has(at(900, 900)) || !box.Has(at(950, 900)) {
			t.Errorf("rubbing clean paper has %v drawn again", box)
		}
	}
	n.with(func(t *Tools) { t.Tool = Writes })
	n.Down(at(150, 300), surface.Nib{Rubber: true})
	if n.Up(); count(n) != 4 {
		t.Errorf("the pen's other end left %d strokes", count(n))
	}
	n.with(func(t *Tools) { t.Tool = RubsRound })
	if draws(n, round(50, 50, 250, 150)...); count(n) != 3 {
		t.Errorf("what is circled is not rubbed out: %d strokes", count(n))
	}
	if draws(n, round(800, 800, 900, 900)...); count(n) != 3 {
		t.Error("circling nothing rubbed something out")
	}
	n.Empty()
	past = len(n.past)
	if n.Empty(); !n.Page().Blank() || len(n.past) != past {
		t.Error("the page is not emptied once")
	}
}

// An app may tell something of its own in the note's place; a save that goes well takes it off.
func TestTelling(t *testing.T) {
	t.Parallel()
	n := NewKit(nil, func(Tools) {}, &testkit.Log{}).Jot(nil)
	if n.Tell("The app says so."); n.Note() != "The app says so." {
		t.Errorf("it says %q", n.Note())
	}
	if !n.Saved(nil) || n.Note() != "" {
		t.Errorf("it still says %q", n.Note())
	}
}

func TestUndoAndRedo(t *testing.T) {
	t.Parallel()
	_, n := written(t)
	if n.CanUndo() || n.CanRedo() || !n.Undo().Empty() {
		t.Error("a new notebook has something to undo")
	}
	draws(n, at(100, 100), at(200, 100))
	draws(n, at(100, 300), at(200, 300))
	if box := n.Undo(); count(n) != 1 || box.Y0 < 250 || !n.CanRedo() {
		t.Errorf("undone in %v leaving %d", box, count(n))
	}
	if n.Redo(); count(n) != 2 || n.CanRedo() {
		t.Errorf("made again there are %d", count(n))
	}
	n.Undo()
	if draws(n, at(100, 500), at(200, 500)); n.CanRedo() {
		t.Error("a new stroke leaves something to make again")
	}
	n.AddPage()
	if box := n.Undo(); box != ink.Whole || n.Where() != "Page 1 of 1" {
		t.Errorf("a page undone is %v on %q", box, n.Where())
	}
	n.Down(at(10, 10), surface.Plain)
	if !n.Undo().Empty() {
		t.Error("undone in the middle of a stroke")
	}
	n.Up()
	for range mostUndone + 5 {
		draws(n, at(100, 100), at(200, 100))
	}
	if len(n.past) != mostUndone {
		t.Errorf("%d changes are kept", len(n.past))
	}
}

func TestPagesLayersAndPaper(t *testing.T) {
	t.Parallel()
	_, n := written(t)
	draws(n, at(100, 100), at(200, 100))
	n.Rule(ink.Squared)
	n.AddPage()
	if n.Where() != "Page 2 of 2" || n.Page().Paper != ink.Squared || n.At() != 1 || n.Pages() != 2 {
		t.Errorf("a new page is %q on paper %d", n.Where(), n.Page().Paper)
	}
	if n.Turn(0); count(n) != 1 {
		t.Error("the first page lost its ink")
	}
	for _, no := range []LayerDoes{LayerUp, LayerDown, LayerMerge} {
		past := len(n.past)
		if n.Layer(no); n.LayerCan(no) || len(n.past) != past {
			t.Errorf("%d was done with one layer", no)
		}
	}
	n.Layer(LayerAdd)
	draws(n, at(100, 200), at(200, 200))
	draws(n, at(100, 220), at(200, 220))
	n.Layer(LayerDown)
	if n.Page().On != 0 || count(n) != 2 || LayerName(n.Page().On) != "Layer 1" {
		t.Errorf("moved down it is on %d with %d", n.Page().On, count(n))
	}
	n.Layer(LayerUp)
	n.OnLayer(0)
	n.HideLayer(0)
	if !n.Page().Layers[0].Hidden || count(n) != 1 {
		t.Error("the lower layer is not hidden")
	}
	if box := draws(n, at(100, 400), at(200, 400)); n.Page().Layers[0].Hidden || box != ink.Whole {
		t.Error("writing on a hidden layer does not show it")
	}
	n.OnLayer(1)
	if n.Layer(LayerMerge); count(n) != 4 || len(n.Page().Layers) != 1 {
		t.Errorf("merged there are %d", count(n))
	}
	if n.Layer(LayerDrop); !n.Page().Blank() {
		t.Error("the only layer dropped has ink")
	}
	if n.RemovePage(); n.Pages() != 1 {
		t.Errorf("%d pages", n.Pages())
	}
}

func TestSavingSaysNothingTwice(t *testing.T) {
	t.Parallel()
	_, n := written(t)
	if !n.Saved(errFull) || n.Saved(errFull) {
		t.Error("the note is told more than once")
	}
}

// A box is written in with one pen whatever the notebook has in hand; the eraser
// rubs out what was there before.
func TestWritingInABox(t *testing.T) {
	t.Parallel()
	k, n := written(t)
	n.Take(Tools{Tool: Selects, Hue: ink.Red})
	n = k.Jot(nil)
	from, to := ink.Point{X: 100, Y: 100}, ink.Point{X: 200, Y: 100}
	n.Down(from, surface.Plain)
	n.Moved(to, surface.Plain)
	if len(n.Strokes()) != 1 || len(n.Page().Layer().Strokes) != 0 {
		t.Error("the stroke being drawn is not among those shown")
	}
	n.Up()
	if got := n.Strokes(); len(got) != 1 || got[0].Pen != ink.Ballpoint || got[0].Hue != ink.Black {
		t.Fatalf("wrote %+v", got)
	}
	n = k.Jot(n.Strokes())
	n.Down(from, surface.Nib{Rubber: true})
	n.Moved(to, surface.Nib{Rubber: true})
	n.Up()
	if got := n.Strokes(); len(got) != 0 {
		t.Errorf("%d strokes left", len(got))
	}
}
