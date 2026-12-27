package atlas

import (
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Table is where things stand side by side: the names of the rows as wide as Names, the cells
// of each thing under its column, all of them within Rows. Air is the most that may stand between
// two rows where there is room to spare; a size's own at the least.
type Table struct {
	Names, Rows image.Rectangle
	Columns     []image.Rectangle
	Air         int
}

// tabled is a size of the words of the table: from line to line and from the last line of a row
// to the first of the next.
type tabled struct{ px, step, air int }

// tables are the sizes there are, the largest first.
var tables = []tabled{{38, 48, 26}, {36, 45, 22}, {34, 42, 20}, {32, 39, 16}, {30, 36, 12}}

// Compared draws the rows as large as their place holds them.
func (s *Sheet) Compared(rows []atlas.Compared, at Table) {
	r := at.Rows
	lines, as, tall := s.tabled(rows, at)
	if tall > r.Dy() {
		s.Cut = append(s.Cut, "the rows of things side by side")
	}
	more := 0 // between two rows
	if len(rows) > 0 {
		more = max(0, min(at.Air-as.air, (r.Dy()-tall)/len(rows)))
	}
	y := r.Min.Y
	for i, row := range lines {
		s.Ruled(r.Min.X, r.Max.X, y)
		s.tableRow(rows[i], row, at, as, y+more/2)
		y += row.deep*as.step + as.air + more
	}
}

// Holds reports whether a table has room for some rows in one of its sizes.
func (s *Sheet) Holds(rows []atlas.Compared, at Table) bool {
	_, _, tall := s.tabled(rows, at)
	return tall <= at.Rows.Dy()
}

// tabled are the rows in the largest size that their place holds; in the least where none does.
func (s *Sheet) tabled(rows []atlas.Compared, at Table) (lines []tableRow, as tabled, tall int) {
	for _, as = range tables {
		if lines, tall = s.tableRows(rows, at, as); tall <= at.Rows.Dy() {
			break
		}
	}
	return lines, as, tall
}

// tableRow is a row broken into lines: its name's and those of each cell; deep is the most
// that one of them takes.
type tableRow struct {
	name  []string
	cells [][]string
	deep  int
}

// From a column's edge to its words and from them to the next column; atlas.Unlike stands in
// the width of its sign at the end of a row's name.
const cellIn, cellOut, signWide = 12, 12, 44

func (s *Sheet) tableRows(rows []atlas.Compared, at Table, as tabled) (out []tableRow, tall int) {
	for _, row := range rows {
		t := tableRow{name: s.Broken(row.Name, at.Names.Dx()-signWide, as.px, canvas.SansBold)}
		t.deep = len(t.name)
		for i, cell := range row.Cells {
			t.cells = append(t.cells, s.Parted(cell, at.Columns[i].Dx()-cellIn-cellOut, as.px, canvas.Sans))
			t.deep = max(t.deep, len(t.cells[i]))
		}
		out, tall = append(out, t), tall+t.deep*as.step+as.air
	}
	return out, tall
}

func (s *Sheet) tableRow(row atlas.Compared, t tableRow, at Table, as tabled, y int) {
	y += as.step // the first baseline
	column := func(lines []string, x, room, least int, st canvas.Style) {
		for i, l := range lines {
			s.Shrunk(l, image.Pt(x, y+i*as.step), room, st, canvas.Start, as.px, least)
		}
	}
	column(t.name, at.Names.Min.X, at.Names.Dx()-signWide, LeastPx, canvas.SansBold)
	if row.Differs {
		s.Say(atlas.Unlike, image.Pt(at.Names.Max.X, y), as.px, canvas.SansBold, theme.Black, canvas.End)
	}
	for i, cell := range t.cells {
		r := at.Columns[i]
		column(cell, r.Min.X+cellIn, r.Dx()-cellIn-cellOut, as.px, canvas.Sans)
	}
}

// Without draws the empty place of a photograph that none is held of with words that say so;
// brief stands there where they have no room.
func (s *Sheet) Without(words, brief string, r image.Rectangle) {
	const edge, wordy = 3, 230
	s.Panel(r, 0, edge, theme.White, theme.Grey)
	if r.Dx() >= wordy {
		s.Word(words, r)
		return
	}
	s.Label(brief, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(LeastPx)), r.Dx(), LeastPx, canvas.Sans, canvas.Middle)
}
