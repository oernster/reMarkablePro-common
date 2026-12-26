package atlas

import (
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"
)

// Pad draws the notebooks.
func (p *Painter) Pad() writing.Drawer { return p.pad }

// Notes draws a page of everything written, the start of each in the writer's own
// hand.
func (p *Painter) Notes(of []atlas.Written, page int) Drawn {
	const inside, nameDown, sortDown, pagesDown, apart = 34, 92, 160, 216, 24
	s, at := p.Headed(atlas.NotesTitle), p.g.Notes
	s.StyledText(atlas.LatestFirst, s.g.Width-KindRight, KindY, SmallPx, canvas.Sans, theme.Black, canvas.End)
	pages := screens.Pages(len(of), len(at.Rows))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(of), len(at.Rows), page)
	for i, n := range of[from:to] {
		r := at.Rows[i]
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		split := r.Min.X + at.Words
		s.Fill(image.Rect(split, r.Min.Y, split+screens.ButtonEdge, r.Max.Y), theme.Black)
		x, room := r.Min.X+inside, at.Words-inside-apart
		s.Shrunk(n.Name, image.Pt(x, r.Min.Y+nameDown), room, canvas.SansBold, canvas.Start, CountPx, KeyPx)
		s.Label(n.Sort, image.Pt(x, r.Min.Y+sortDown), room, LongPx, canvas.Sans, canvas.Start)
		s.Label(n.Pages, image.Pt(x, r.Min.Y+pagesDown), room, LongPx, canvas.Sans, canvas.Start)
		s.hand(image.Rect(split+apart, r.Min.Y+apart/2, r.Max.X-apart, r.Max.Y-apart/2), n.Strokes)
		s.Spot(r, OpenNotes, from+i)
	}
	s.Arrow(at.Earlier, -1, page > 0, Turn, page-1)
	s.Arrow(at.Later, 1, page < pages-1, Turn, page+1)
	s.StyledText(fmt.Sprintf("Page %d of %d", page+1, pages), s.g.Width/2, at.PlaceY, FigurePx, canvas.Sans, theme.Black, canvas.Middle)
	return s.Along(Contents, Find, Bookmarks)
}

// hand draws the start of what is written inside r on the lines of its paper: as
// large as on its own page, else as small as fits down to a half.
func (s *Sheet) hand(r image.Rectangle, of []ink.Stroke) {
	const smallest = 0.5
	most := s.p.pad.Geometry().Scale
	box, scale, to := start(r, of, smallest*most, most)
	for _, y := range writing.Lines(box.Y0, box.Y0+float64(r.Dy())/scale) {
		row := int(to(ink.Point{Y: y}).Y)
		s.Fill(image.Rect(r.Min.X, row, r.Max.X, row+1), theme.Line)
	}
	s.Hand(r, of, smallest*most, most)
}

// Hand draws the start of what is written inside r, a unit of its page between least and most
// pixels, without the lines of the paper.
func (s *Sheet) Hand(r image.Rectangle, of []ink.Stroke, least, most float64) {
	_, _, to := start(r, of, least, most)
	part := s.Img.SubImage(r).(*image.RGBA)
	for _, st := range of {
		writing.Ink(part, st, to)
	}
}

// start is where the start of what is written goes in r: what it covers, its scale and the
// place of a point.
func start(r image.Rectangle, of []ink.Stroke, least, most float64) (box ink.Box, scale float64, to func(ink.Point) ink.Point) {
	box = ink.Covered(of)
	scale = min(max(least, min(float64(r.Dx())/(box.X1-box.X0), float64(r.Dy())/(box.Y1-box.Y0))), most)
	return box, scale, func(p ink.Point) ink.Point {
		return ink.Point{X: float64(r.Min.X) + (p.X-box.X0)*scale, Y: float64(r.Min.Y) + (p.Y-box.Y0)*scale, W: p.W * scale}
	}
}
