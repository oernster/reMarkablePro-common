package atlas

import (
	"cmp"
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// The strip of buttons along the foot of a page.
const (
	buttonGap   = 16
	arrowAcross = 110
	// saysAcross is wide enough for what comes of asking for an article, in portrait.
	saysAcross = 370
	overStrip  = 22 // from what is over it
)

// Across is where a page's parts start and how wide they are.
func (g Geometry) Across() (x, w int) {
	if g.Wide() {
		return Margin, g.Room()
	}
	return Side, SideRoom
}

// End is the lowest a page's parts over its strip of buttons reach.
func (g Geometry) End() int { return g.Pager.Earlier.Min.Y - overStrip }

func (g Geometry) strip() image.Rectangle {
	x, w := g.Across()
	return rect(x, g.Pager.Earlier.Min.Y, w, g.Pager.Earlier.Dy())
}

// Along are n buttons in the strip.
func (g Geometry) Along(n int) []image.Rectangle {
	if n == 0 {
		return nil
	}
	return Grid(g.strip(), n, 1, buttonGap)
}

// Stepped are n buttons in the strip between the arrows to what stands before and after. In portrait
// the last is as wide as what comes of asking for an article and the others share the rest, unless the
// app has them equal and that leaves it room enough.
func (g Geometry) Stepped(n int) (earlier, later image.Rectangle, strip []image.Rectangle) {
	earlier, later = Ends(g.strip(), arrowAcross)
	between := image.Rect(earlier.Max.X+buttonGap, earlier.Min.Y, later.Min.X-buttonGap, earlier.Max.Y)
	equal := Grid(between, n, 1, buttonGap)
	if g.Wide() || n == 1 || g.EvenButtons && equal[n-1].Dx() >= saysAcross {
		return earlier, later, equal
	}
	says := between
	says.Min.X = says.Max.X - saysAcross
	between.Max.X = says.Min.X - buttonGap
	return earlier, later, append(Grid(between, n-1, 1, buttonGap), says)
}

// Button is one in the strip: its label and what a tap on it asks for. One that is On is that
// of what shows now. An idle one leads nowhere now: it is grey and does not answer.
type Button struct {
	Label    string
	Act      Act
	At       int
	On, Idle bool
}

// Choice draws a button whose label may be smaller than other buttons' where its place is
// narrow or on two lines where it is narrower; one that is on is white on black.
func (s *Sheet) Choice(r image.Rectangle, label string, on bool, act Act, at int) {
	const inside = 15
	room := r.Dx() - inside - inside
	px := s.Fitting(label, room, canvas.SansBold, LongPx, LeastPx)
	switch fits := s.WidthOf(label, px, canvas.SansBold) <= room; {
	case on:
		if !fits {
			s.Cut = append(s.Cut, label)
		}
		screens.ButtonOn(s.Canvas, r, label, px)
	case fits:
		screens.Button(s.Canvas, r, label, px)
	default:
		s.Card(r)
		s.InTwo(label, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2), room, px, canvas.SansBold, canvas.Middle)
	}
	s.Spot(r, act, at)
}

// Pressed draws buttons in their places.
func (s *Sheet) Pressed(at []image.Rectangle, of ...Button) {
	for i, b := range of {
		if b.Idle {
			s.idle(at[i], b.Label)
			continue
		}
		s.Choice(at[i], b.Label, b.On, b.Act, b.At)
	}
}

// idle draws a button that leads nowhere now.
func (s *Sheet) idle(r image.Rectangle, label string) {
	const inside = 15
	px := s.Fitting(label, r.Dx()-inside-inside, canvas.SansBold, LongPx, LeastPx)
	s.Panel(r, 0, screens.ButtonEdge, theme.White, screens.InkOf(false))
	s.Say(label, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px)), px, canvas.SansBold, theme.Idle, canvas.Middle)
}

// Place is a page of a list: the first of its lines and the one after its last. Onward is what
// the button to the page after says, "Next" where it is empty.
type Place struct {
	Page, Pages, From, To int
	Onward                string
}

// PlaceIn is the page asked for of a list with each lines on a page: the one that has the
// line chosen where page is less than nought, the last where there are fewer.
func PlaceIn(lines, each, page, chosen int) Place {
	if page < 0 {
		page = chosen / each
	}
	pages := screens.Pages(lines, each)
	page = min(page, pages-1)
	from, to := screens.OnPage(lines, each, page)
	return Place{Page: page, Pages: pages, From: from, To: to}
}

// Turning draws the buttons of a list: those that turn it round some of its own. A list of
// one page has nothing to turn to. Before the first page comes the last.
func (s *Sheet) Turning(t Place, own ...Button) {
	if t.Pages == 1 {
		s.Pressed(s.g.Along(len(own)), own...)
		return
	}
	const place, down = 1, 64 // where it says which page it is
	before, after := Button{Label: "Earlier", Act: Turn, At: t.Page - 1}, Button{Label: cmp.Or(t.Onward, "Next"), Act: Turn, At: t.Page + 1}
	if t.Page == 0 {
		before = Button{Label: "Last page", Act: Turn, At: t.Pages - 1}
	}
	if t.Page == t.Pages-1 {
		after = Button{Label: "First page", Act: Turn}
	}
	at := s.g.Along(len(own) + place + 2)
	last := len(at) - 1
	s.Pressed(at[:last-place], append([]Button{before}, own...)...)
	said := at[last-place] // it answers no tap, so it is no button
	s.Label(fmt.Sprintf("%d of %d", t.Page+1, t.Pages), image.Pt(said.Min.X+said.Dx()/2, said.Min.Y+down), said.Dx(), LongPx, canvas.SansBold, canvas.Middle)
	s.Pressed(at[last:], after)
}

// Between draws the arrows to the things before and after; it answers n places of one width
// between them, for a page that may have no article.
func (s *Sheet) Between(n int) []image.Rectangle {
	strip := s.g.strip()
	earlier, later := Ends(strip, arrowAcross)
	s.arrows(earlier, later)
	strip.Min.X, strip.Max.X = earlier.Max.X+buttonGap, later.Min.X-buttonGap
	return Grid(strip, n, 1, buttonGap)
}

func (s *Sheet) arrows(earlier, later image.Rectangle) {
	s.Arrow(earlier, -1, true, Move, -1)
	s.Arrow(later, 1, true, Move, 1)
}

// Stepped draws buttons between the arrows to the things before and after, then the one to
// the article; says is what came of asking for that, empty for nothing.
func (s *Sheet) Stepped(of []Button, says string) {
	earlier, later, strip := s.g.Stepped(len(of) + 1)
	s.arrows(earlier, later)
	s.Pressed(strip, of...)
	s.ReadIt(strip[len(of)], says)
}

// Footed draws a page's own buttons between the arrows to the things before and after, then the
// one to its article where there is one. A page with neither has its sources there. says is what
// came of asking for the article.
func (s *Sheet) Footed(own []Button, article bool, says string) {
	if article {
		s.Stepped(own, says)
		return
	}
	if len(own) == 0 {
		own = []Button{{Label: atlas.FiguresName, Act: Behind}}
	}
	s.Pressed(s.Between(len(own)), own...)
}
