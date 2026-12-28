package atlas

import (
	"cmp"
	"image"

	"remarkablepro-common/ui/canvas"
)

// Leads is where the ways to other pages stand along the foot of a page, under "See also" where it has
// no Title of its own: the baseline of those words and the buttons, one row over another where they need
// more.
type Leads struct {
	Title   string
	X, Room int
	TitleY  int // with one row
	Top     int // of the last row
	// OneRow is for a page with room for no more: a long name then stands on two lines.
	OneRow bool
	// Beside has the words before the buttons, where those have room for one row there.
	Beside bool
}

// The sizes of those buttons.
const (
	LeadTall   = 78
	leadGap    = 16
	leadTitle  = 104 // from the foot of the page's parts up to the baseline of the words
	leadAsk    = 86  // up to the buttons
	leadLetter = 50  // over the words
	leadPx     = 36  // the size of the words
	besideLead = 80  // what a button takes beside its name
	leadBeside = 200 // what the words take before a row, leadDrop from its top to their baseline
	leadDrop   = 52
	leadOver   = 12 // over a row with the words before it
)

// Leads are those places on a page, so wide from x on.
func (g Geometry) Leads(x, room int) Leads {
	return Leads{X: x, Room: room, TitleY: g.End() - leadTitle, Top: g.End() - leadAsk}
}

// up is how much higher than one row so many begin.
func up(rows int) int { return (rows - 1) * (LeadTall + leadGap) }

// leadsBeside is at with the words before one row of these names; false where they stand over them.
func (s *Sheet) leadsBeside(names []string, at Leads) (Leads, bool) {
	in := at
	in.Beside, in.X, in.Room = false, at.X+leadBeside, at.Room-leadBeside
	return in, at.Beside && len(s.leadRows(names, in)) == 1
}

// Over is the lowest that what stands over the ways to these pages may reach.
func (s *Sheet) Over(names []string, at Leads) int {
	rows := len(s.leadRows(names, at))
	if rows == 0 {
		return at.Top + LeadTall
	}
	if _, ok := s.leadsBeside(names, at); ok {
		return at.Top - leadOver
	}
	return at.TitleY - up(rows) - leadLetter
}

// leadAsks is how wide a button has to be for a name in a size.
func (s *Sheet) leadAsks(name string, px int) int {
	return s.WidthOf(name, px, canvas.Sans) + besideLead
}

// leastLead is the smallest size of the names before a row of them breaks.
func (s *Sheet) leastLead(at Leads) int {
	if s.g.WholeLeads && !at.OneRow {
		return KeyPx
	}
	return LeastPx
}

// leadRows are the names row by row, each name with the room it asks.
func (s *Sheet) leadRows(names []string, at Leads) (rows [][]string) {
	if at.OneRow && len(names) > 0 {
		return [][]string{names}
	}
	left, least := 0, s.leastLead(at)
	for _, n := range names {
		asks := s.leadAsks(n, least)
		if len(rows) == 0 || asks+leadGap > left {
			rows, left = append(rows, nil), at.Room+leadGap
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], n)
		left -= asks + leadGap
	}
	if s.g.WholeLeads {
		s.even(rows, at.Room, least)
	}
	return rows
}

// even hands names down from a row to the one after it while that has fewer by more than one and room.
func (s *Sheet) even(rows [][]string, room, px int) {
	for i := len(rows) - 1; i > 0; i-- {
		for len(rows[i-1]) > len(rows[i])+1 {
			last := len(rows[i-1]) - 1
			more := append([]string{rows[i-1][last]}, rows[i]...)
			asks := (len(more) - 1) * leadGap
			for _, n := range more {
				asks += s.leadAsks(n, px)
			}
			if asks > room {
				break
			}
			rows[i-1], rows[i] = rows[i-1][:last], more
		}
	}
}

// LeadOn draws the ways to other pages, each a button that asks for act with its place among
// them: as wide as each other where every name has room, else as wide as its name asks.
func (s *Sheet) LeadOn(names []string, at Leads, act Act) {
	rows := s.leadRows(names, at)
	if len(rows) == 0 {
		return
	}
	title := image.Pt(at.X, at.TitleY-up(len(rows)))
	if in, ok := s.leadsBeside(names, at); ok {
		title.Y, at, rows = at.Top+leadDrop, in, s.leadRows(names, in)
	}
	s.Label(cmp.Or(at.Title, "See also"), title, at.Room, leadPx, canvas.SansBold, canvas.Start)
	place, y := 0, at.Top-up(len(rows))
	for _, row := range rows {
		for i, box := range s.leadBoxes(row, at, y, len(rows) > 1) {
			s.Linked(box, row[i], act, place)
			place++
		}
		y += LeadTall + leadGap
	}
}

// leadBoxes are the places of one row. One name alone among more rows is no wider than it asks.
func (s *Sheet) leadBoxes(row []string, at Leads, y int, among bool) []image.Rectangle {
	boxes := Grid(image.Rect(at.X, y, at.X+at.Room, y+LeadTall), len(row), 1, leadGap)
	most, all, least := 0, 0, s.leastLead(at)
	for _, n := range row {
		most, all = max(most, s.leadAsks(n, KeyPx)), all+s.leadAsks(n, least)
	}
	free := at.Room - all - (len(row)-1)*leadGap
	switch {
	case among && len(row) == 1:
		boxes[0].Max.X = min(boxes[0].Max.X, at.X+most)
	case most > boxes[0].Dx() && free >= 0:
		x := at.X
		for i, n := range row {
			wide := s.leadAsks(n, least)
			wide += free * wide / all
			boxes[i].Min.X, boxes[i].Max.X = x, x+wide
			x += wide + leadGap
		}
	}
	return boxes
}
