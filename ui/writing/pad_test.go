package writing

import (
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
)

// Writing draws only what changed and is kept by itself.
func TestWritingWithThePen(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.screen.Parts()
	r.line(600)
	r.again(written + "1 strokes")
	for i, p := range r.screen.Parts() {
		if p.Empty() || p.Dx()*p.Dy() > portrait.Width*portrait.Height/10 {
			t.Errorf("part %d is %v", i, p)
		}
	}
	w.save <- time.Time{}
	testkit.Eventually(t, "the ink kept", func() bool { return r.books.Writes() == 1 })
	r.does(Finish, 0)
	if r.left() {
		t.Error("the run is over")
	}
}

// The menu opens by the pen, which taps on it, then comes back to the page; it
// may end the run instead.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.stroke(portrait.Menu.Min.Add(portrait.Menu.Size().Div(2)))
	r.sees("menu over " + written)
	if writes, _ := r.screen.Writing(); writes {
		t.Error("the pen writes on the menu")
	}
	r.menus <- false
	r.sees(written + "0 strokes")
	r.line(600)
	r.does(Menu, 0)
	r.sees("menu")
	r.menus <- true
	if !r.left() || r.kept().Written() != 1 {
		t.Error("the run goes on or the ink is lost")
	}
}

// What was written last is kept as the window closes.
func TestTheEndKeepsTheInk(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.line(600)
	r.screen.Close()
	if !r.left() || r.kept().Written() != 1 {
		t.Error("the run goes on or the ink is lost")
	}
}

// A panic is told on the screen, with the way to the menu; nothing is drawn over
// it.
func TestAFaultIsTold(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.does(Tool, BarPaper)
	r.again("open 6")
	r.does(PickPaper, int(broken))
	r.sees("fault paper bug")
	r.screen.Parts()
	r.line(600)
	if got := r.screen.Parts(); len(got) != 0 {
		t.Errorf("%v is drawn over what it says", got)
	}
	r.does(Menu, 0)
	r.sees("menu over fault paper bug")
	r.menus <- true
	r.left()
}

// A line drawn and held still is made straight.
func TestHoldingStillStraightens(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.screen.Pen(surface.Pen{Phase: surface.Down, At: image.Pt(300, 600), Nib: surface.Plain})
	for x := 320; x <= 900; x += 20 {
		r.screen.Pen(surface.Pen{Phase: surface.Moved, At: image.Pt(x, 600+x%3), Nib: surface.Plain})
	}
	r.settled()
	w.still <- time.Time{}
	r.screen.Pen(surface.Pen{Phase: surface.Up, At: image.Pt(900, 600), Nib: surface.Plain})
	r.again("1 strokes")
	r.does(Finish, 0)
	r.left()
	if got := r.kept().Page().Layer().Strokes[0].Points; len(got) != 2 {
		t.Errorf("the line has %d points", len(got))
	}
}

// Pages, layers and paper; what holds ink is asked about
// before it goes.
func TestPagesLayersAndPaper(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.does(AddPage, 0)
	r.sees("Page 2 of 2")
	r.does(Undo, BarUndo)
	r.again("Page 1 of 1")
	r.does(Redo, BarRedo)
	r.again("Page 2 of 2")
	r.does(RemovePage, 0)
	r.sees("Page 1 of 1")
	r.line(600)
	r.does(AddPage, 0)
	r.sees("Page 2 of 2, 0 strokes")
	r.does(Turn, 0)
	r.sees("Page 1 of 2, 1 strokes")
	r.does(RemovePage, 0)
	r.sees("choose "+notebook.RemovePageAsk, notebook.RemovePageYes)
	r.chooses(1)
	r.sees("Page 1 of 2, 1 strokes")

	r.does(Tool, BarLayers)
	r.again("open 5")
	r.does(DoLayer, int(notebook.LayerAdd))
	r.sees("0 strokes, open 5")
	r.does(OnLayer, 0)
	r.sees("1 strokes, open 5")
	r.does(HideLayer, 1)
	r.sees("1 strokes, open 5")
	r.does(DoLayer, int(notebook.LayerDrop))
	r.sees("choose " + notebook.DropLayerAsk)
	r.chooses(0)
	r.sees("0 strokes, open 5")
	r.does(Tool, BarPaper)
	r.again("open 6")
	r.does(PickPaper, int(ink.Dotted))
	r.sees("open 6")
	r.does(Finish, 0)
	r.left()
	if p := r.kept().Pages[0]; p.Paper != ink.Dotted || len(p.Layers) != 1 {
		t.Errorf("the page kept is %+v", p)
	}
}

// On its side a half shows at a time; the pen writes where it is put.
func TestWritingOnItsSide(t *testing.T) {
	t.Parallel()
	r, _ := writing(t)
	r.screen.Turn(t, surface.Landscape)
	r.sees("lower false")
	r.does(Half, 0)
	r.sees("lower true")
	bottom := landscape.Area.Max
	r.stroke(image.Pt(100, bottom.Y-1), image.Pt(bottom.X-100, bottom.Y-1))
	r.does(Finish, 0)
	r.left()
	const slack = 2
	if at := r.kept().Page().Layer().Strokes[0].Points[0]; at.Y < ink.Height-slack || at.Y > ink.Height {
		t.Errorf("written at %v", at)
	}
}

// Ink that cannot be saved is said to be so and stays; leaving takes a
// second tap. A panic while saving is told the same way.
func TestInkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	r, w := writing(t)
	r.books.Set(nil, errFull, nil)
	r.line(600)
	w.save <- time.Time{}
	testkit.Eventually(t, "the failure in the log", func() bool { return r.log.Says("saving a notebook: " + errFull.Error()) })
	r.again("1 strokes", notebook.NotKept)
	r.does(Finish, 0)
	r.sees("1 strokes", notebook.NotKept)
	r.does(Finish, 0)
	r.left()
	if err := tried(func() error { panic("pen bug") }); err == nil {
		t.Error("a panic while saving is not told")
	}
}
