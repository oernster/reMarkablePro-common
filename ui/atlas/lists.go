package atlas

import (
	"cmp"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Titled is a sheet with a title at its head.
func (p *Painter) Titled(title string) *Sheet {
	s := p.Blank()
	s.StyledText(title, s.g.Width/2, screens.StoryTitleY, screens.StoryTitlePx, canvas.SansBold, theme.Black, canvas.Middle)
	return s
}

// Bar draws the buttons that leave and turn pages.
func (s *Sheet) Bar(page, pages int) {
	s.p.reader.PageBar(s.Canvas, page, pages, screens.BackLabel)
	s.Turns(s.g.Reader, page, pages, Back, Turn)
}

// Bookmarks draws a page of the pages kept with the button that keeps the one
// behind it, the one that lists the notes if any are written and note,
// which says what came of the last tap.
func (p *Painter) Bookmarks(rows []atlas.Listed, keeps, written bool, note string, page int) Drawn {
	s, at := p.Titled(atlas.BookmarksTitle), p.g.Lists
	keep, all := at.Action, at.Action
	if keeps && written {
		keep, all = at.Halves[0], at.Halves[1]
	}
	if keeps {
		s.Button(keep, atlas.KeepLabel, false, Keep, 0)
	}
	if written {
		s.Button(all, atlas.AllNotes, false, AllNotes, 0)
	}
	if note == "" && len(rows) == 0 {
		note = atlas.NoBookmarks
	}
	list := at.Rows
	if note != "" { // the last row's place says it
		foot := list[len(list)-1]
		list = list[:len(list)-1]
		s.Warn(note, image.Pt(foot.Min.X, foot.Min.Y+foot.Dy()/2), foot.Dx(), 2)
	}
	pages := screens.Pages(len(rows), len(list))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(rows), len(list), page)
	for i, row := range rows[from:to] {
		s.listed(list[i], row, Bookmark)
	}
	s.Bar(page, pages)
	return s.MenuAlone()
}

// Find draws the search: what has been typed, a page of what it found, else what
// is said when it finds none and the keyboard.
func (p *Painter) Find(of atlas.Search, page int) Drawn {
	return p.Searching(cmp.Or(of.Title, atlas.FindTitle), of, page, Look, Key)
}

// Searching is Find for a search of an app's own: look is what a row asks for and key what a
// key of the board does.
func (p *Painter) Searching(title string, of atlas.Search, page int, look, key Act) Drawn {
	s, at := p.Titled(title), p.g.Lists
	keys.Typed(s.Canvas, at.Typed, of.Typed, keys.Px)
	pages := screens.Pages(len(of.Rows), len(at.Found))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(of.Rows), len(at.Found), page)
	for i, row := range of.Rows[from:to] {
		s.listed(at.Found[i], row, look)
	}
	if of.None != "" {
		const down = 66
		first := at.Found[0]
		s.Warn(of.None, image.Pt(first.Min.X, first.Min.Y+down), s.roomOf(of, first), 2)
	}
	if of.Ask != "" {
		s.offered(of.Says)
	}
	s.Board(key)
	s.Bar(page, pages)
	return s.MenuAlone()
}

// Board draws the keys of the search, each of which asks for act.
func (s *Sheet) Board(act Act) {
	keys.Draw(s.Canvas, s.g.Lists.Keys)
	for i, k := range s.g.Lists.Keys {
		s.Spot(k.Box, act, i)
	}
}

// Entered is what has been typed once a key of the board is tapped.
func (l Lists) Entered(typed string, key int) string {
	k := l.Keys[key]
	return atlas.Entered(typed, k.Types, k.Does == keys.Delete)
}

// listed draws a line of a list: its name over the smaller line, with a cross that
// removes it if it may be.
func (s *Sheet) listed(r image.Rectangle, row atlas.Listed, act Act) {
	const nameDown, underDown, side, reach = 66, 122, 120, 22
	tap := r
	if row.Removable {
		b := image.Rect(r.Max.X-side, r.Min.Y, r.Max.X, r.Max.Y)
		tap.Max.X = b.Min.X
		Cross(s.Canvas, float64(b.Min.X+side/2), float64(b.Min.Y+b.Dy()/2), reach)
		s.Spot(b, Remove, row.At)
	}
	s.Shrunk(row.Name, image.Pt(r.Min.X, r.Min.Y+nameDown), tap.Dx(), canvas.SansBold, canvas.Start, ReadPx, LeastPx)
	s.Shrunk(row.Under, image.Pt(r.Min.X, r.Min.Y+underDown), tap.Dx(), canvas.Sans, canvas.Start, SmallPx, LeastPx)
	s.Fill(image.Rect(r.Min.X, r.Max.Y-2, r.Max.X, r.Max.Y), theme.Line)
	s.Spot(tap, act, row.At)
}
