package leaf

import (
	"image"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/writing"
)

// Deps are what the composition root of an app hands over. Fault titles the screen that says the app
// itself failed; Asks offers Wikipedia where Find finds nothing.
type Deps struct {
	loop.Tablet
	Fault    string
	Asks     bool
	Desk     *leaves.Desk
	Painters loop.Painters[*Painter]
}

// Run builds the run loop of an app of leaves, opening on its front page.
func Run(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: d.Fault, Asks: d.Asks, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// pages are the app's own as the loop shows them.
type pages struct {
	desk     *leaves.Desk
	painters loop.Painters[*Painter]
	acts     []Action // of the frame drawn last
	ready    *Drawn   // a frame drawn to know its boxes, which is to show next
}

// Boxes are those of the page showing to write in; nil for one with none.
func (a *pages) Boxes(l surface.Layout) writing.Boxed {
	a.ready = nil
	if !a.desk.Penned() {
		return nil
	}
	return &penned{pages: a, draw: func() Drawn { return Shown(a.desk, a.painters.For(l), "") }}
}

// Page is what is showing, drawn.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	d := a.ready
	if d == nil || says != "" {
		drawn := Shown(a.desk, a.painters.For(l), says)
		d = &drawn
	}
	a.ready, a.acts = nil, d.Acts
	return d.Drawn
}

// Shown is the page a desk is on, drawn by p.
func Shown(desk *leaves.Desk, p *Painter, says string) Drawn {
	if of, inner := desk.Leaf(); inner {
		return p.Leaf(of, desk.Head(), desk.Page().From, says)
	}
	return p.Front(desk.Front())
}

// Tap does what the place tapped asks for.
func (a *pages) Tap(_ surface.Layout, s atlas.Spot, at image.Point) { Answer(a.desk, a.acts[s.At](at)) }

// Answer has a desk do what a place of a page asks for.
func Answer(desk *leaves.Desk, act leaves.Act) {
	if act.Kind == turns {
		desk.TurnTo(act.By)
		return
	}
	desk.Do(act)
}

// Turn and Leave have nothing to keep: the desk knows which rows show.
func (a *pages) Turn(int) {}
func (a *pages) Leave()   {}
