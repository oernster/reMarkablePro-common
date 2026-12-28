package atlas

import (
	"image"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

// Picking is where one thing of many is asked for: the question, the groups to go to and a page
// of the things.
type Picking struct {
	Asks          Column
	Groups, Cards []image.Rectangle
}

// Picking are the places with room for so many groups.
func (g Geometry) Picking(groups int) Picking {
	const (
		askDown, groupsDown = 46, 72
		button, gap, under  = 96, 16, 20
		cards               = 12 // on a page in either layout
	)
	x, w := g.Across()
	across, beside := 3, 2
	if g.Wide() {
		across, beside = 5, 3
	}
	down := (groups + across - 1) / across
	all := rect(x, PageTop+groupsDown, w, down*(button+gap)-gap)
	return Picking{
		Asks: Column{X: x, Room: w, TitleY: PageTop + askDown}, Groups: Grid(all, across, down, gap),
		Cards: Grid(image.Rect(x, all.Max.Y+under, x+w, g.End()), beside, cards/beside, gap),
	}
}

// Pickable is one of the things: what shows it, which needs no Box, its name, the word for what
// it is where that has to be said and a smaller line. The words of one that nothing shows, neither
// held nor drawn otherwise, have the whole of its card.
type Pickable struct {
	Shown
	Name, Tag, Under string
}

// PickGroup is some of them under a name.
type PickGroup struct {
	Name string
	Of   []Pickable
}

// Picking draws a page of things to pick one from, those of one group alone on a page. page is
// that of all the groups' pages; below 0 it is the first of the group near. A tap on a thing asks
// for pick with its place among all of them; back is the button beside those that turn the pages.
func (s *Sheet) Picking(from *Photographs, question string, groups []PickGroup, at Picking, near, page int, pick Act, back Button) {
	s.Shrunk(question, image.Pt(at.Asks.X, at.Asks.TitleY), at.Asks.Room, canvas.SansBold, canvas.Start, LongPx, LeastPx)
	starts, pages := make([]int, len(groups)+1), 0
	for i, g := range groups {
		starts[i] = pages
		pages += screens.Pages(len(g.Of), len(at.Cards))
	}
	starts[len(groups)] = pages
	if page < 0 {
		page = starts[near]
	}
	page = min(page, pages-1)
	before := 0 // the things of the groups before
	for i, g := range groups {
		on := page >= starts[i] && page < starts[i+1]
		s.Choice(at.Groups[i], g.Name, on, Turn, starts[i])
		if on {
			first, last := screens.OnPage(len(g.Of), len(at.Cards), page-starts[i])
			s.pickCards(from, g.Of[first:last], at.Cards, pick, before+first)
		}
		before += len(g.Of)
	}
	s.Turning(Place{Page: page, Pages: pages}, back)
}

// pickCards draws some things to pick, the first of which has a place among all.
func (s *Sheet) pickCards(from *Photographs, of []Pickable, cards []image.Rectangle, pick Act, first int) {
	const (
		inside, aside, namePx = 8, 16, KeyPx
		nameAside             = 14     // from the name to the edge of the card
		nameDown, underUp     = 46, 52 // the middle of the name from the top, the first line under it from the foot
		step, most            = 36, 2
	)
	shown := make([]Shown, len(of))
	for i, c := range of {
		r := cards[i]
		s.Card(r)
		photo := r.Inset(inside)
		photo.Max.X = photo.Min.X + photo.Dy()
		shown[i] = c.Shown
		shown[i].Box = photo
		x := photo.Max.X + aside
		if !c.Held && c.Otherwise == nil {
			x = photo.Min.X + aside
		}
		room := r.Max.X - inside - x
		s.InTwo(c.Name, image.Pt(x, r.Min.Y+nameDown), room+inside-nameAside, namePx, canvas.SansBold, canvas.Start)
		at := x
		if c.Tag != "" { // it stands before the first line
			at = s.Tag(c.Tag, image.Pt(x, r.Max.Y-underUp), LeastPx) + aside
		}
		s.cardLines(c.Under, image.Pt(at, r.Max.Y-underUp), x, r.Max.X-inside, step, most)
		s.Spot(r, pick, first+i)
	}
	s.Photographs(from, true, false, shown...)
}

// cardLines draws words from at on, then under it from left on, each line no further than right.
func (s *Sheet) cardLines(words string, at image.Point, left, right, step, most int) {
	words = strings.Join(strings.Fields(words), " ")
	first := s.Broken(words, right-at.X, LeastPx, canvas.Sans)[0]
	lines := []string{first}
	if rest := words[min(len(words), len(first)):]; rest != "" {
		lines = append(lines, s.Broken(rest, right-left, LeastPx, canvas.Sans)...)
	}
	if len(lines) > most {
		s.Cut = append(s.Cut, words)
	}
	for _, l := range lines {
		s.Label(l, at, right-at.X, LeastPx, canvas.Sans, canvas.Start)
		at = image.Pt(left, at.Y+step)
	}
}
