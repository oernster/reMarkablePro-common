package writing

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
)

const (
	undoFingers = 2
	redoFingers = 3
)

// Drawer draws a notebook in one layout.
type Drawer interface {
	Geometry() Geometry
	Page(n *notebook.Notebook, l Look) Drawn
	// Part draws part of a page again on a frame drawn before.
	Part(frame *image.RGBA, n *notebook.Notebook, l Look, part image.Rectangle) Drawn
	// Around is every pixel what is selected takes with its buttons.
	Around(n *notebook.Notebook, l Look) image.Rectangle
}

// Pad writes in notebooks on Screen. Session runs the shared screens on it;
// After waits (time.After in production). Menu shows the app's corner menu
// over the page and answers whether the run is over; Fault draws the screen that says in words
// that the app itself failed.
type Pad struct {
	Screen  Screen
	Drawer  func(surface.Layout) Drawer
	Session screens.Session
	Menu    func(ctx context.Context, over screens.Over) (gone bool)
	Fault   func(detail string) *image.RGBA
	// Own answers a tap on a place of the app's own; nil for an app with none.
	Own func(Spot, *notebook.Notebook) Then
}

// Then is what a tap on a place of an app's own comes to.
type Then int

const (
	Stays Then = iota // only the strip and the note may look different
	Whole             // all of the page may
	Taken             // the app took the notebook away: it is left with nothing more saved
)

// Run shows a notebook to be written in until the reader leaves it, when the
// pen taps again and colours have their own refresh back; gone reports that the
// run is over instead. What was written is saved either way.
func (p Pad) Run(ctx context.Context, n *notebook.Notebook) (gone bool) {
	b := &open{Pad: p, n: n}
	defer func() {
		b.flush()
		b.refresh(false)
		b.Screen.Write(false)
	}()
	b.Screen.Write(true)
	b.draw()
	for !b.left && !gone {
		select {
		case <-ctx.Done():
			return true
		case <-b.Screen.Closed():
			return true
		case <-b.Screen.Turns():
			b.draw()
		case <-b.still:
			b.guard(b.straighten)
		case <-b.unsaved:
			b.save()
		case <-b.Settling:
			b.guard(b.settle)
		case err := <-b.saving:
			b.guard(func() { b.saved(err) })
		case fingers := <-b.Screen.Hands():
			b.guard(func() { b.hand(fingers) })
		case m := <-b.Screen.Pens():
			b.guard(func() { gone = b.pen(ctx, m) })
		case at := <-b.Screen.Taps():
			gone = b.tap(ctx, at)
		}
	}
	return gone
}

// open is the notebook being written in.
type open struct {
	Pad
	n    *notebook.Notebook
	look Look
	left bool // the reader is done with it
	// taken is whether the app took it away, so that nothing more is saved.
	taken bool

	shown  screens.Showing
	frame  *image.RGBA // what is showing; nil when it is another screen
	spots  []Spot
	layout surface.Layout
	around image.Rectangle // what the selection takes on it
	panel  image.Rectangle
	marks  marks
	quick  bool // the refresh is the one ink needs
	Inking

	pressing bool             // the pen is tapping rather than writing
	still    <-chan time.Time // until the pen has been held still
	unsaved  <-chan time.Time // until the next save
	saving   chan error       // answers the save under way; nil when none is
	warned   bool             // told on leaving that it is not saved
}

// marks are what the page shows beside its ink.
type marks struct {
	undo, redo, pastes bool
	note, where        string
}

func (b *open) marked() marks {
	return marks{b.n.CanUndo(), b.n.CanRedo(), Pastes(b.n, b.look), b.n.Note(), b.n.Where()}
}

func (b *open) drawer() Drawer { return b.Drawer(b.layout) }

func (b *open) geometry() Geometry { return b.drawer().Geometry() }

// refresh asks for the refresh ink needs, else for the one colours do.
func (b *open) refresh(quick bool) {
	if b.quick == quick {
		return
	}
	b.quick = quick
	if err := b.Screen.Quick(quick); err != nil {
		b.Session.Log.Printf("the refresh mode: %v", err)
	}
}

// draw shows the whole page in the layout the screen is in.
func (b *open) draw() {
	b.guard(func() {
		b.layout = b.Screen.Layout()
		d := b.drawer().Page(b.n, b.look)
		b.spots = d.Spots
		b.shown.Show(b.Session, d.Frame)
		b.frame, b.panel, b.marks = d.Frame, d.Panel, b.marked()
		b.around = b.drawer().Around(b.n, b.look)
		b.changed()
		b.refresh(true)
	})
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (b *open) guard(work func()) (faulted bool) {
	defer func() {
		if p := recover(); p != nil {
			faulted = true
			b.frame, b.spots = nil, []Spot{{Box: b.geometry().Menu, Act: Menu}}
			b.shown.Show(b.Session, b.Fault(fmt.Sprint(p)))
		}
	}()
	work()
	return false
}

// pen takes a movement of the pen with all that wait behind it, then redraws
// what they changed at once.
func (b *open) pen(ctx context.Context, p surface.Pen) (gone bool) {
	var box ink.Box
	for more := true; more; {
		if p.Phase == surface.Down {
			b.pressing = b.presses(p.At)
			if !b.pressing && b.look.Open != Shut {
				b.look.Open = Shut
				b.retooled()
			}
		}
		if !b.pressing {
			circled := b.n.Loop() != nil
			if p.Phase == surface.Up {
				b.still = nil
			}
			box = box.With(b.Moves(b.n, b.geometry().OnPage(p.At, b.look.Lower), p))
			if circled && b.n.Loop() == nil {
				b.Settling = b.Session.After(DarkFor)
			}
		} else if p.Phase == surface.Up {
			b.pressing = false
			b.redraw(box)
			b.changed()
			return b.tap(ctx, p.At)
		}
		select {
		case p = <-b.Screen.Pens():
		default:
			more = false
		}
	}
	if b.Held = b.Held.With(box); b.Now() {
		b.settle()
	}
	b.changed()
	return false
}

// settle shows what the pen changed since it was last shown. After ink is taken
// off, the screen is left alone for a while.
func (b *open) settle() {
	box := b.Due()
	b.redraw(box)
	if b.Takes && !box.Empty() {
		wait := SettleFor
		if b.n.Dragging() {
			wait = DarkFor // it takes off what it drew the time before
		}
		b.Settling = b.Session.After(wait)
	}
}

// presses reports whether the pen put down at a pixel is on a button rather
// than on the page.
func (b *open) presses(at image.Point) bool {
	if b.frame == nil || at.In(b.panel) || !at.In(b.geometry().Area) {
		return true
	}
	for _, s := range b.spots {
		if at.In(s.Box) {
			return true
		}
	}
	return false
}

// redraw draws again what an area of the page takes on the screen, with the
// selection and the marks that are different now.
func (b *open) redraw(box ink.Box) {
	if b.frame == nil {
		return
	}
	g := b.geometry()
	part := g.Pixels(box, b.look.Lower)
	if !part.Empty() {
		if part = part.Inset(-Edge); !g.Strip.Empty() {
			part = part.Intersect(g.Area) // or each line by it draws the strip again
		}
	}
	if around := b.drawer().Around(b.n, b.look); around != b.around {
		part = part.Union(around).Union(b.around)
		b.around = around
	}
	b.part(part)
	if now := b.marked(); now != b.marks {
		if now.note != b.marks.note {
			b.part(g.Note)
		}
		if now.pastes != b.marks.pastes {
			b.part(g.Paste)
		}
		if now.where != b.marks.where {
			b.part(g.Foot)
		}
		b.marks = now
		b.part(g.Bar[BarUndo].Union(g.Bar[BarRedo]))
	}
}

// part draws part of the notebook again and shows it.
func (b *open) part(r image.Rectangle) {
	if r = r.Intersect(b.frame.Bounds()); r.Empty() {
		return
	}
	d := b.drawer().Part(b.frame, b.n, b.look, r)
	b.spots, b.panel = d.Spots, d.Panel
	if err := b.Screen.ShowPart(b.frame, r); err != nil {
		b.Session.Log.Printf("showing a part: %v", err)
	}
}

// changed sets the waits that what was just done calls for.
func (b *open) changed() {
	if b.n.Stirred() {
		b.still = b.Session.After(StillFor)
	}
	if b.n.Unsaved() && b.unsaved == nil && b.saving == nil {
		b.unsaved = b.Session.After(SaveAfter)
	}
}

// straighten straightens what the pen has drawn, held still long enough.
func (b *open) straighten() {
	b.still = nil
	if box := b.n.Still(); !box.Empty() {
		b.redraw(box)
	}
}

// hand answers fingers tapping together.
func (b *open) hand(fingers int) {
	switch fingers {
	case undoFingers:
		b.redraw(b.n.Undo())
	case redoFingers:
		b.redraw(b.n.Redo())
	default:
		return
	}
	b.changed()
}

// tap answers a tap. One on nothing shuts the choices it is beside.
func (b *open) tap(ctx context.Context, at image.Point) (gone bool) {
	s, ok := spots.Hit(b.spots, at, func(a Act) bool { return a == Menu })
	if !ok {
		if b.look.Open != Shut && !at.In(b.panel) {
			b.look.Open = Shut
			b.guard(func() { b.retooled(); b.changed() })
		}
		return false
	}
	quickly := false
	if b.guard(func() {
		if s.Act >= Own {
			b.own(s)
			quickly = true
		} else if quickly = b.picks(s) || b.inks(s.Act); quickly {
			b.changed()
		} else {
			gone = b.does(ctx, s)
		}
	}) {
		return false // the screen that says so stays
	}
	if !quickly && !gone && !b.left {
		b.draw()
	}
	return gone
}

// aside runs a screen beside the page, on which the pen taps.
func (b *open) aside(show func()) {
	b.Screen.Write(false)
	defer b.Screen.Write(true)
	show()
}
