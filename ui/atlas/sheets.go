package atlas

import (
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
)

// The sizes of a page of everything held of a thing.
const (
	wholePx, wholeStep = KeyPx, 46
	wholeGap           = 14  // under a row
	wholeNote          = 14  // from a name to the note beside it
	wholeApart         = 24  // from a name to its value
	valueAt            = 400 // where a long value starts beside its name
	mostBeside         = 3   // lines of one that do; a longer one has the whole width under it
)

// whole is a heading or a figure in its place: y is its top.
type whole struct {
	page   int
	at     Column
	y      int
	title  string
	row    atlas.Row
	values []string
	under  bool
}

func (r whole) tall() int {
	lines := max(1, len(r.values))
	if r.under {
		lines++
	}
	return lines*wholeStep + wholeGap
}

// Sheets draws a page of everything held of a thing, whose values may be long: each figure's
// name, whose it is and what its source says of it.
func (s *Sheet) Sheets(groups []atlas.Group, columns []Column, foot, page int) Place {
	all, pages := s.wholes(groups, columns, foot)
	page = min(max(0, page), pages-1)
	for _, r := range all {
		if r.page == page {
			s.whole(r)
		}
	}
	return Place{Page: page, Pages: pages}
}

// wholes places groups down columns, page after page. A heading never stands at the foot of a
// column without a figure under it.
func (s *Sheet) wholes(groups []atlas.Group, columns []Column, foot int) (out []whole, pages int) {
	const headed = 62 // what a heading takes
	page, column, y := 0, 0, columns[0].TitleY
	for _, g := range groups {
		for i, r := range g.Rows {
			row := s.wholeOf(r, columns[0].Room)
			tall := row.tall()
			if i == 0 {
				tall += headed
			}
			if y+tall > foot && y > columns[column].TitleY {
				if column++; column == len(columns) {
					column, page = 0, page+1
				}
				y = columns[column].TitleY
			}
			if i == 0 {
				out = append(out, whole{page: page, at: columns[column], y: y, title: g.Title})
				y += headed
			}
			row.page, row.at, row.y = page, columns[column], y
			out, y = append(out, row), y+row.tall()
		}
	}
	return out, page + 1
}

func (s *Sheet) wholeOf(r atlas.Row, room int) whole {
	name := s.WidthOf(r.Label, wholePx, canvas.SansBold) + wholeApart
	if r.Note != "" {
		name += wholeNote + s.WidthOf(r.Note, notePx, canvas.Sans)
	}
	out := whole{row: r}
	if s.WidthOf(r.Value, wholePx, canvas.Sans) <= room-name {
		return out
	}
	from := max(valueAt, name)
	if out.values = s.Parted(r.Value, room-from, wholePx, canvas.Sans); len(out.values) > mostBeside {
		out.values, out.under = s.Parted(r.Value, room, wholePx, canvas.Sans), true
	}
	return out
}

func (s *Sheet) whole(r whole) {
	const down, ruleUp = 38, 6 // the first line from its top; the rule from the next row
	x, y := r.at.X, r.y+down
	if r.title != "" {
		s.Barred(image.Rect(x, r.y, x+r.at.Room, r.y+HeadBar), r.title)
		return
	}
	end := s.Label(r.row.Label, image.Pt(x, y), r.at.Room, wholePx, canvas.SansBold, canvas.Start)
	if r.row.Note != "" {
		end = s.Label(r.row.Note, image.Pt(end+wholeNote, y), r.at.X+r.at.Room-end-wholeNote, notePx, canvas.Sans, canvas.Start)
	}
	if r.values == nil {
		s.Label(r.row.Value, image.Pt(x+r.at.Room, y), r.at.Room, wholePx, canvas.Sans, canvas.End)
	}
	from := max(x+valueAt, end+wholeApart)
	if r.under {
		from, y = x, y+wholeStep
	}
	for i, l := range r.values {
		s.Label(l, image.Pt(from, y+i*wholeStep), x+r.at.Room-from, wholePx, canvas.Sans, canvas.Start)
	}
	s.Ruled(x, x+r.at.Room, r.y+r.tall()-ruleUp)
}
