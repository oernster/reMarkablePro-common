package atlas

import (
	"image"

	"remarkablepro-common/ui/canvas"
)

// Leads is where the ways to other pages stand along the foot of a page, under "See also": the
// baseline of those words and the buttons, one row over another where they need more.
type Leads struct {
	X, Room int
	TitleY  int // with one row
	Top     int // of the last row
	// OneRow is for a page with room for no more: a long name then stands on two lines.
	OneRow bool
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
)

// Leads are those places on a page, so wide from x on.
func (g Geometry) Leads(x, room int) Leads {
	return Leads{X: x, Room: room, TitleY: g.End() - leadTitle, Top: g.End() - leadAsk}
}

// up is how much higher than one row so many begin.
func up(rows int) int { return (rows - 1) * (LeadTall + leadGap) }

// Over is the lowest that what stands over the ways to these pages may reach.
func (s *Sheet) Over(names []string, at Leads) int {
	rows := len(s.leadRows(names, at))
	if rows == 0 {
		return at.Top + LeadTall
	}
	return at.TitleY - up(rows) - leadLetter
}

// leadAsks is how wide a button has to be for a name in a size.
func (s *Sheet) leadAsks(name string, px int) int {
	return s.WidthOf(name, px, canvas.Sans) + besideLead
}

// leadRows are the names row by row, each name with the room it asks.
func (s *Sheet) leadRows(names []string, at Leads) (rows [][]string) {
	if at.OneRow && len(names) > 0 {
		return [][]string{names}
	}
	left := 0
	for _, n := range names {
		asks := s.leadAsks(n, LeastPx)
		if len(rows) == 0 || asks+leadGap > left {
			rows, left = append(rows, nil), at.Room+leadGap
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], n)
		left -= asks + leadGap
	}
	return rows
}

// LeadOn draws the ways to other pages, each a button that asks for act with its place among
// them: as wide as each other where every name has room, else as wide as its name asks.
func (s *Sheet) LeadOn(names []string, at Leads, act Act) {
	rows := s.leadRows(names, at)
	if len(rows) == 0 {
		return
	}
	s.Label("See also", image.Pt(at.X, at.TitleY-up(len(rows))), at.Room, leadPx, canvas.SansBold, canvas.Start)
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
	most, all := 0, 0
	for _, n := range row {
		most, all = max(most, s.leadAsks(n, KeyPx)), all+s.leadAsks(n, LeastPx)
	}
	free := at.Room - all - (len(row)-1)*leadGap
	switch {
	case among && len(row) == 1:
		boxes[0].Max.X = min(boxes[0].Max.X, at.X+most)
	case most > boxes[0].Dx() && free >= 0:
		x := at.X
		for i, n := range row {
			wide := s.leadAsks(n, LeastPx)
			wide += free * wide / all
			boxes[i].Min.X, boxes[i].Max.X = x, x+wide
			x += wide + leadGap
		}
	}
	return boxes
}
