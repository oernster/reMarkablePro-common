package notebook

import (
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
)

// doing is what the pen is doing while it is down.
type doing int

const (
	nothing doing = iota
	drawing
	rubbing
	circling
	dragging // what is selected
)

// grip is the part of a selection's box that is dragged: inside it, one of its
// corners or the circle above it.
type grip int

const (
	noGrip grip = iota
	inside
	corner
	turner
)

// Where a selection is held, in the page's units.
const (
	// TurnerUp is from the top of the box to the middle of the circle.
	TurnerUp = 58
	// gripReach is how far from a corner or the circle the pen still has it.
	gripReach = 44
)

const (
	// apart is the least between a stroke's points; closer ones add nothing.
	apart = 1
	// settles is the share of a new width a line takes at each point, so its
	// edge stays smooth while the pressure jumps.
	settles = 0.3
	// steady is how far the pen may stray and still be held still.
	steady = 6
	// tapped is how far it may stray in a tap.
	tapped = 12
	// leastLoop is how far a loop reaches at least; a smaller one that takes no
	// ink was meant as a tap.
	leastLoop = 40
	// pasteBeside is how far down and across from what is selected the Paste
	// button puts a copy.
	pasteBeside = 60
)

// hand is the pen while it is down.
type hand struct {
	does   doing
	before ink.Book // as it was when the pen came down
	first  ink.Point
	last   ink.Point
	line   []ink.Point // the stroke or the loop so far
	strays bool        // too far for a tap
	loops  bool        // far enough for a loop
	set    bool        // the stroke has become a shape
	gone   ink.Box     // where a rubber took ink
	passed ink.Box     // where it has been

	rest    ink.Point // where the pen was last found to have moved on
	stirred bool

	grip     grip
	about    ink.Point    // the corner that stays, else the middle
	from     ink.Point    // the corner that is dragged
	selected []ink.Stroke // as they were
}

// Down puts the pen on the page at p; like Moved and Up it answers where the
// page is now different.
func (n *Notebook) Down(p ink.Point, nib surface.Nib) ink.Box {
	n.Up()
	n.hand = hand{before: n.book, first: p, last: p, rest: p, stirred: true}
	h := &n.hand
	t := n.Tools()
	switch {
	case nib.Rubber || t.Tool == Rubs:
		n.picked = nil
		h.does = rubbing
		return n.rub(p)
	case t.Tool == Selects || t.Tool == RubsRound:
		if h.grip = n.gripped(p); h.grip != noGrip {
			h.does, h.selected = dragging, n.Page().Taken(n.picked)
			return ink.Box{}
		}
		h.does, h.line = circling, []ink.Point{p}
		return ink.Box{}
	}
	h.does = drawing
	pen, thickness, _ := t.Draws()
	p.W = pen.Width(thickness, nib.Pressure, nib.Tilt, p, p)
	h.line = []ink.Point{p}
	box := ink.Around(h.line)
	if n.Page().Layer().Hidden {
		n.book = n.book.With(n.Page().Written())
		box = ink.Whole
	}
	return box
}

// Moved moves the pen to p.
func (n *Notebook) Moved(p ink.Point, nib surface.Nib) ink.Box {
	h := &n.hand
	if !near(h.rest, p, steady) {
		h.rest, h.stirred = p, true
	}
	if !near(h.first, p, tapped) {
		h.strays = true
	}
	if !near(h.first, p, leastLoop) {
		h.loops = true
	}
	switch h.does {
	case rubbing:
		return n.rub(p)
	case dragging:
		return n.drag(p)
	case drawing, circling:
		last := h.line[len(h.line)-1]
		if h.set || near(last, p, apart) {
			return ink.Box{}
		}
		if h.does == drawing {
			pen, thickness, _ := n.Tools().Draws()
			w := pen.Width(thickness, nib.Pressure, nib.Tilt, last, p)
			p.W = last.W + (w-last.W)*settles
		}
		h.line = append(h.line, p)
		return ink.Around([]ink.Point{last, p})
	}
	return ink.Box{}
}

func near(a, b ink.Point, by float64) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy < by*by
}

// Up lifts the pen where it last was.
func (n *Notebook) Up() ink.Box {
	h := n.hand
	n.hand = hand{}
	switch h.does {
	case drawing:
		pen, _, hue := n.Tools().Draws()
		s := ink.Drawn(pen, hue, h.line)
		n.book = n.book.With(n.Page().Written(s))
		box := s.Box()
		if h.before.Page().Layer().Hidden {
			box = ink.Whole
		}
		n.did(h.before, box)
		return box
	case rubbing:
		if !h.gone.Empty() {
			n.did(h.before, h.gone)
		}
		return h.gone.With(h.passed)
	case dragging:
		if h.strays {
			n.did(h.before, ink.Covered(h.selected).With(n.chosen()))
		}
	case circling:
		return n.circled(h)
	}
	return ink.Box{}
}

// rub rubs out from where the pen was to p. It answers where the rubber passed
// even with no ink there: the screen can still show a trace of what was, which
// goes only when that place is drawn again (seen on the tablet).
func (n *Notebook) rub(p ink.Point) ink.Box {
	h := &n.hand
	reach := reaches[n.Tools().Rubber]
	page, gone := n.Page().Rubbed(h.last, p, reach)
	passed := ink.Around([]ink.Point{h.last, p}).Grown(reach)
	h.last, h.gone, h.passed = p, h.gone.With(gone), h.passed.With(passed)
	if !gone.Empty() {
		n.book = n.book.With(page)
	}
	return gone.With(passed)
}

// circled ends a loop: it selects what is inside, else rubs that out. A tap
// ends a selection; with none, it pastes.
func (n *Notebook) circled(h hand) ink.Box {
	loop := ink.Around(h.line)
	had := len(n.picked) > 0
	n.picked = nil
	at := n.Page().Circled(h.line)
	if !h.strays || !h.loops && len(at) == 0 {
		if n.Tools().Tool == Selects && !had && len(n.kit.clipboard) > 0 {
			return n.paste(h.first).With(loop)
		}
		return loop
	}
	if n.Tools().Tool == Selects {
		n.picked = at
	} else if len(at) > 0 {
		box := ink.Covered(n.Page().Taken(at))
		n.changes(n.Page().Replaced(at, nil), box)
		return loop.With(box)
	}
	return loop
}

// Selected is the box round what is selected; false when nothing is.
func (n *Notebook) Selected() (ink.Box, bool) { return n.chosen(), len(n.picked) > 0 }

func (n *Notebook) chosen() ink.Box { return ink.Covered(n.Page().Taken(n.picked)) }

// gripped is the part of the selection's box the pen has at p, with the point
// it is dragged about.
func (n *Notebook) gripped(p ink.Point) grip {
	b, any := n.Selected()
	if !any {
		return noGrip
	}
	h := &n.hand
	h.about = b.Centre()
	if near(p, ink.Point{X: h.about.X, Y: b.Y0 - TurnerUp}, gripReach) {
		return turner
	}
	for _, c := range [][2]ink.Point{
		{{X: b.X0, Y: b.Y0}, {X: b.X1, Y: b.Y1}}, {{X: b.X1, Y: b.Y0}, {X: b.X0, Y: b.Y1}},
		{{X: b.X1, Y: b.Y1}, {X: b.X0, Y: b.Y0}}, {{X: b.X0, Y: b.Y1}, {X: b.X1, Y: b.Y0}},
	} {
		if near(p, c[0], gripReach) {
			h.from, h.about = c[0], c[1]
			return corner
		}
	}
	if b.Has(p) {
		return inside
	}
	return noGrip
}

// drag moves, resizes or turns what is selected.
func (n *Notebook) drag(p ink.Point) ink.Box {
	h := &n.hand
	if !h.strays {
		return ink.Box{}
	}
	dx, dy := p.X-h.first.X, p.Y-h.first.Y
	change := ink.Shift(dx, dy)
	switch h.grip {
	case corner:
		change = ink.Resize(h.about, h.from, ink.Point{X: h.from.X + dx, Y: h.from.Y + dy})
	case turner:
		change = ink.Turn(h.about, h.first, p)
	}
	was := n.chosen()
	n.book = n.book.With(n.Page().Replaced(n.picked, ink.ChangedAll(h.selected, change)))
	return was.With(n.chosen())
}

// Drawing is the stroke the pen is drawing; false when it is not.
func (n *Notebook) Drawing() (ink.Stroke, bool) {
	if n.hand.does != drawing {
		return ink.Stroke{}, false
	}
	pen, _, hue := n.Tools().Draws()
	return ink.Drawn(pen, hue, n.hand.line), true
}

// Dragging reports whether the pen is dragging what is selected.
func (n *Notebook) Dragging() bool { return n.hand.does == dragging }

// Loop is the line it is circling with, nil when it is not.
func (n *Notebook) Loop() []ink.Point {
	if n.hand.does != circling {
		return nil
	}
	return n.hand.line
}

// Stirred reports whether the pen has moved on since it was last asked: the
// wait until it is held still then starts afresh.
func (n *Notebook) Stirred() bool {
	was := n.hand.stirred
	n.hand.stirred = false
	return was
}

// Still tells that the pen was held still: a stroke near a shape becomes it.
func (n *Notebook) Still() ink.Box {
	h := &n.hand
	if h.does != drawing || h.set {
		return ink.Box{}
	}
	shape, is := ink.Straightened(h.line)
	if !is {
		return ink.Box{}
	}
	was := ink.Around(h.line)
	h.line, h.set = shape, true
	return was.With(ink.Around(shape))
}

// Copy keeps what is selected to be pasted, Cut takes it out as well and
// Delete only takes it out.
func (n *Notebook) Copy() { n.kit.clipboard = n.Page().Taken(n.picked) }

func (n *Notebook) Cut() ink.Box {
	n.Copy()
	return n.Delete()
}

func (n *Notebook) Delete() ink.Box {
	box, at := n.chosen(), n.picked
	n.picked = nil
	n.changes(n.Page().Replaced(at, nil), box)
	return box
}

// Pastes reports whether there is anything to paste; Forget empties it.
func (n *Notebook) Pastes() bool { return len(n.kit.clipboard) > 0 }
func (n *Notebook) Forget()      { n.kit.clipboard = nil }

// Paste puts what was copied beside what is selected, else in the middle of
// view, the part of the page that shows.
func (n *Notebook) Paste(view ink.Box) ink.Box {
	if !n.Pastes() {
		return ink.Box{}
	}
	at := view.Centre()
	if b, any := n.Selected(); any {
		c := b.Centre()
		if beside := (ink.Point{X: c.X + pasteBeside, Y: c.Y + pasteBeside}); view.Has(beside) {
			at = beside
		}
	}
	return n.paste(at)
}

// paste puts what was copied about a point, selected.
func (n *Notebook) paste(p ink.Point) ink.Box {
	n.picked = nil
	c := ink.Covered(n.kit.clipboard).Centre()
	put := ink.ChangedAll(n.kit.clipboard, ink.Shift(p.X-c.X, p.Y-c.Y))
	box := ink.Covered(put)
	if n.Page().Layer().Hidden {
		box = ink.Whole
	}
	n.changes(n.Page().Written(put...), box)
	all := len(n.Page().Layer().Strokes)
	for i := all - len(put); i < all; i++ {
		n.picked = append(n.picked, i)
	}
	return box
}
