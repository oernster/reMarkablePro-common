// Package spots is a frame being drawn that keeps the places on it that answer
// a tap, so that what is drawn and what answers cannot differ; also the words
// that had to be cut to fit, so that a test can hold that none were. What a tap
// asks for is an app's own type.
package spots

import (
	"image"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Spot is a place that answers a tap: Act is what it asks for, At which one.
type Spot[A any] struct {
	Box image.Rectangle
	Act A
	At  int
}

// Hit is the spot at a pixel. Those that wide picks answer a little beyond
// their edges too, once none is at the pixel itself.
func Hit[A any](of []Spot[A], at image.Point, wide func(A) bool) (Spot[A], bool) {
	for _, s := range of {
		if at.In(s.Box) {
			return s, true
		}
	}
	for _, s := range of {
		if wide(s.Act) && screens.MenuHit(s.Box, at) {
			return s, true
		}
	}
	return Spot[A]{}, false
}

// Sheet is a frame being drawn.
type Sheet[A any] struct {
	canvas.Canvas
	Spots []Spot[A]
	Cut   []string
}

// Spot makes box answer a tap.
func (s *Sheet[A]) Spot(box image.Rectangle, act A, at int) {
	s.Spots = append(s.Spots, Spot[A]{box, act, at})
}

// Words draws one line cut to room and answers where it ends.
func (s *Sheet[A]) Words(words string, at image.Point, room, px int, st canvas.Style) int {
	fitted := text.FitWords(words, s.StyledFits(room, px, st))
	if fitted != words {
		s.Cut = append(s.Cut, words)
	}
	return s.StyledText(fitted, at.X, at.Y, px, st, theme.Black, canvas.Start)
}

// Block draws words in most lines of room; it answers the next baseline.
func (s *Sheet[A]) Block(words string, at image.Point, room, step, most, px int, st canvas.Style) int {
	s.Fit(words, room, most, px, st)
	return s.Start(words, at, room, step, most, px, st)
}

// Start draws as much of words as most lines hold, for words whose rest is
// told elsewhere.
func (s *Sheet[A]) Start(words string, at image.Point, room, step, most, px int, st canvas.Style) int {
	return screens.Lines(s.Canvas, words, at.X, at.Y, step, room, at.Y+(most-1)*step, px, st)
}

// Fit reports whether most lines of room hold words, which are cut if not.
func (s *Sheet[A]) Fit(words string, room, most, px int, st canvas.Style) bool {
	whole := len(s.Wrapped(words, room, most+1, px, st)) <= most
	if !whole {
		s.Cut = append(s.Cut, words)
	}
	return whole
}

// Wrapped is words in at most most lines of room.
func (s *Sheet[A]) Wrapped(words string, room, most, px int, st canvas.Style) []string {
	return screens.Wrapped(s.Canvas, words, room, most, px, st)
}

// Button draws a button that asks for act; on is one that stands out.
func (s *Sheet[A]) Button(r image.Rectangle, label string, on bool, act A, at int) {
	const inside = 10 // from a button's edge to its label
	s.Fit(label, r.Dx()-inside-inside, 1, screens.StoryPx, canvas.SansBold)
	if on {
		screens.ButtonOn(s.Canvas, r, label, screens.StoryPx)
	} else {
		screens.Button(s.Canvas, r, label, screens.StoryPx)
	}
	s.Spot(r, act, at)
}

// Choice is a button of a row.
type Choice[A any] struct {
	Label string
	On    bool
	Act   A
	At    int
}

// Row draws choices w wide and apart from each other, from the left of r.
func (s *Sheet[A]) Row(r image.Rectangle, w, apart int, of ...Choice[A]) {
	for i, c := range of {
		s.Button(screens.Rect(r.Min.X+i*(w+apart), r.Min.Y, w, r.Dy()), c.Label, c.On, c.Act, c.At)
	}
}

// Arrow draws an arrow that asks for act; one that leads nowhere is grey and
// does not answer.
func (s *Sheet[A]) Arrow(r image.Rectangle, points int, leads bool, act A, at int) {
	screens.Arrow(s.Canvas, r, float64(points), leads)
	if leads {
		s.Spot(r, act, at)
	}
}

// Turns makes the buttons that leave and turn pages, placed in bar, answer.
func (s *Sheet[A]) Turns(bar screens.Geometry, page, pages int, back, turn A) {
	s.Spot(bar.StoryBack, back, 0)
	if page > 0 {
		s.Spot(bar.StoryPrev, turn, page-1)
	}
	if page < pages-1 {
		s.Spot(bar.StoryNext, turn, page+1)
	}
}

// Foot draws the controls along the foot with the menu's button, which ask for
// lead and menu.
func (s *Sheet[A]) Foot(p *screens.Painter, foot screens.Foot, marked int, lead, menu A) {
	p.Foot(s.Canvas, foot, marked)
	for i, r := range p.FootCells(foot, marked) {
		s.Spot(r, lead, i)
	}
	s.Spot(foot.Menu, menu, 0)
}
