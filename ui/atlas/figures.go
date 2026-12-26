package atlas

import (
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// EveryFigure is the button to every figure of a thing.
const EveryFigure = "Every figure"

// Figures draws a page of every figure of a thing. says is what came of asking for
// its article, empty for nothing.
func (p *Painter) Figures(h atlas.Head, of atlas.Figures, page int, says string) Drawn {
	const between = 40
	s, at := p.Head(h), p.g.Figures
	symbol := s.WidthOf(of.Symbol, TilePx, canvas.Sans)
	s.Shrunk(of.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room-symbol-between, canvas.SansBold, canvas.Start, TitlePx, LongPx)
	s.Say(of.Symbol, image.Pt(at.Name.X+at.Name.Room, at.Name.TitleY), TilePx, canvas.Sans, theme.Black, canvas.End)
	s.Label(of.Under, image.Pt(at.Name.X, at.UnderY), at.Name.Room, KeyPx, canvas.Sans, canvas.Start)
	pages := s.Grouped(of.Groups, at.Columns, at.Foot, FiguresStep, page)
	buttons := s.Pager(page, pages)
	s.Press(buttons[0], p.firsts.Act[h.Subject], of.At, of.Back)
	s.ReadIt(buttons[1], says)
	return s.Finish(h)
}

// Pager draws the arrows between a list's pages with the place between them; it
// answers where two buttons go beside them.
func (s *Sheet) Pager(page, pages int) []image.Rectangle {
	page = min(page, pages-1)
	return s.Stepping(fmt.Sprintf("Page %d of %d", page+1, pages), Turn, page > 0, page < pages-1, page-1, page+1)
}

// Stepping draws the arrows to what stands before and after with words between
// them; before and after are what each asks for. It answers as Pager does.
func (s *Sheet) Stepping(words string, act Act, earlier, later bool, before, after int) []image.Rectangle {
	at := s.g.Pager
	s.Arrow(at.Earlier, -1, earlier, act, before)
	s.Arrow(at.Later, 1, later, act, after)
	s.Shrunk(words, image.Pt(at.Place.X, at.Place.TitleY), at.Place.Room, canvas.Sans, canvas.Middle, LongPx, LeastPx)
	return at.Buttons(2)
}

// put is a row or a heading where it goes: its page, its column and its top.
type put struct {
	page, column, y int
	title           string
	row             atlas.Row
	// notes and values go on lines of their own where they do not fit beside the
	// name. heads are the lines of a head; in is how far in a row under one starts.
	notes, values, heads []string
	in                   int
}

// FiguresStep is from one figure to the next where there is room for them.
const FiguresStep = 61

const (
	sheetHead = 74
	noteStep  = 44 // from a line of a note to the next
	headIn    = 30 // how far in the rows under a head stand
	headAir   = 24 // what a head takes over its lines
	sheetPx   = SmallPx
)

// laid places groups down columns, page after page. A heading never stands at the
// foot of a column without a figure under it.
func (s *Sheet) laid(groups []atlas.Group, columns []Column, foot, step int) (out []put, pages int) {
	page, column, y := 0, 0, columns[0].TitleY
	fits := func(tall int) {
		if y+tall <= foot {
			return
		}
		if column++; column == len(columns) {
			column, page = 0, page+1
		}
		y = columns[column].TitleY
	}
	for _, g := range groups {
		in := 0
		for i, r := range g.Rows {
			p := put{row: r, in: in}
			if room := columns[0].Room - in; r.Head {
				in, p.in = headIn, 0
				p.heads, p.notes = s.headed(r, columns[0].Room)
			} else if !s.beside(r, room, sheetPx) {
				if s.left(r, room, sheetPx) < 0 {
					p.notes, p.row.Note = s.Broken(r.Note, room, notePx, canvas.Sans), ""
				}
				if r.Value != "" && (!s.beside(p.row, room, sheetPx) || len(p.notes) > 0) {
					p.values = s.Broken(r.Value, room, sheetPx, canvas.SansBold)
				}
			}
			tall := step*(1+len(p.values)) + noteStep*len(p.notes)
			under := 0 // a head never stands without a row under it
			if r.Head {
				tall = headAir + noteStep*(len(p.heads)+len(p.notes))
				if i+1 < len(g.Rows) {
					under = step
				}
			}
			if i == 0 {
				fits(sheetHead + tall + under)
				out = append(out, put{page: page, column: column, y: y, title: g.Title})
				y += sheetHead
			}
			fits(tall + under)
			p.page, p.column, p.y = page, column, y
			out = append(out, p)
			y += tall
		}
	}
	return out, page + 1
}

// headed are the lines of a head and of what stands under it.
func (s *Sheet) headed(r atlas.Row, room int) (heads, notes []string) {
	if r.Label != "" {
		heads = s.Broken(r.Label, room, sheetPx, canvas.SansBold)
	}
	if r.Note != "" {
		notes = s.Broken(r.Note, room, notePx, canvas.Sans)
	}
	return heads, notes
}

// PagesOf is how many pages groups take down columns, step apart.
func (s *Sheet) PagesOf(groups []atlas.Group, columns []Column, foot, step int) int {
	_, pages := s.laid(groups, columns, foot, step)
	return pages
}

// Grouped draws one page of groups of figures, the last where there are fewer; it
// answers how many there are.
func (s *Sheet) Grouped(groups []atlas.Group, columns []Column, foot, step, page int) (pages int) {
	const (
		headDown, headTall, inside = 12, 52, 16
		titleDown, baseUp, ruleUp  = 51, 19, 4 // the last two from the next line
	)
	down, ruleDown := step-baseUp, step-ruleUp
	all, pages := s.laid(groups, columns, foot, step)
	page = min(page, pages-1)
	for _, r := range all {
		if r.page != page {
			continue
		}
		c := columns[r.column]
		if r.title != "" {
			s.Fill(image.Rect(c.X, r.y+headDown, c.X+c.Room, r.y+headDown+headTall), theme.Black)
			s.StyledText(r.title, c.X+inside, r.y+titleDown, KeyPx, canvas.SansBold, theme.White, canvas.Start)
			continue
		}
		if r.row.Head {
			s.head(r, c)
			continue
		}
		c.X, c.Room = c.X+r.in, c.Room-r.in
		s.name(r.row, image.Pt(c.X, r.y+down), c.Room, sheetPx)
		y := r.y + down
		if r.values == nil {
			value, px := s.value(r.row, c.Room, sheetPx)
			s.Say(value, image.Pt(c.X+c.Room, y), px, canvas.SansBold, theme.Black, canvas.End)
		}
		for _, l := range r.notes {
			y += noteStep
			s.Label(l, image.Pt(c.X, y), c.Room, notePx, canvas.Sans, canvas.Start)
		}
		for _, l := range r.values {
			y += step
			s.Label(l, image.Pt(c.X+c.Room, y), c.Room, sheetPx, canvas.SansBold, canvas.End)
		}
		s.Fill(image.Rect(c.X, y+ruleDown-down, c.X+c.Room, y+ruleDown-down+2), theme.Line)
	}
	return pages
}

// head draws the lines of a head with those of its note under them.
func (s *Sheet) head(r put, c Column) {
	const air = 16 // under the last of them
	y := r.y + headAir - air
	for _, l := range r.heads {
		y += noteStep
		s.Label(l, image.Pt(c.X, y), c.Room, sheetPx, canvas.SansBold, canvas.Start)
	}
	for _, l := range r.notes {
		y += noteStep
		s.Label(l, image.Pt(c.X, y), c.Room, notePx, canvas.Sans, canvas.Start)
	}
}
