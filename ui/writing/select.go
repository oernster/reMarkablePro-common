package writing

import (
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Of what is selected, in pixels.
const (
	gripSide   = 36
	gripEdge   = 4
	gripRound  = 20
	dash       = 16
	underDrop  = 36 // from the box to its buttons
	selectWide = 230
	selectTall = 84
)

// selectActs are the buttons of what is selected.
var selectActs = []choice{pick("Copy", false, CopyInk, 0), pick("Cut", false, CutInk, 0), pick("Delete", false, DropInk, 0)}

// Around is every pixel the box round what is selected takes with its buttons;
// none when nothing is.
func (p *Painter) Around(n *notebook.Notebook, l Look) image.Rectangle {
	r, row, any := p.selection(n, l)
	if !any {
		return image.Rectangle{}
	}
	turner := int(notebook.TurnerUp*p.g.Scale) + gripRound
	return image.Rect(r.Min.X, r.Min.Y-turner, r.Max.X, r.Max.Y).Inset(-gripSide).Union(row).Intersect(p.g.Area)
}

// selection is the box round what is selected on the screen and the row of its
// buttons, which goes beneath it, else over it, else inside; any is false when
// nothing selected is on the half that shows.
func (p *Painter) selection(n *notebook.Notebook, l Look) (box, row image.Rectangle, any bool) {
	g := p.g
	b, any := n.Selected()
	if !any || g.Pixels(b, l.Lower).Empty() {
		return box, row, false
	}
	from, to := g.OnScreen(ink.Point{X: b.X0, Y: b.Y0}, l.Lower), g.OnScreen(ink.Point{X: b.X1, Y: b.Y1}, l.Lower)
	box = image.Rect(int(from.X), int(from.Y), int(to.X), int(to.Y))
	wide := len(selectActs)*(selectWide+buttonApart) - buttonApart
	over := int(notebook.TurnerUp*g.Scale) + gripRound + underDrop/2
	y := box.Max.Y + underDrop
	end := g.Area.Max.Y
	if Pastes(n, l) {
		end = g.Paste.Min.Y - buttonApart
	}
	if y+selectTall > end {
		y = box.Min.Y - over - selectTall
	}
	y = max(y, g.Area.Min.Y)
	x := min(max((box.Min.X+box.Max.X-wide)/2, margin), g.Area.Max.X-margin-wide)
	return box, screens.Rect(x, y, wide, selectTall), true
}

// selected draws the box round what is selected with what drags it.
func (s *sheet) selected(n *notebook.Notebook, l Look) {
	r, row, any := s.p.selection(n, l)
	if !any {
		return
	}
	g := s.g
	area := *s
	area.Canvas = canvas.Over(s.p.fonts, s.Img.SubImage(s.Img.Bounds().Intersect(g.Area)).(*image.RGBA))
	for x := r.Min.X; x < r.Max.X; x += 2 * dash {
		for _, y := range []int{r.Min.Y, r.Max.Y} {
			area.Fill(screens.Rect(x, y, min(dash, r.Max.X-x), gripEdge), theme.Black)
		}
	}
	for y := r.Min.Y; y < r.Max.Y; y += 2 * dash {
		for _, x := range []int{r.Min.X, r.Max.X} {
			area.Fill(screens.Rect(x, y, gripEdge, min(dash, r.Max.Y-y)), theme.Black)
		}
	}
	for _, x := range []int{r.Min.X, r.Max.X} {
		for _, y := range []int{r.Min.Y, r.Max.Y} {
			area.Panel(screens.Rect(x-gripSide/2, y-gripSide/2, gripSide, gripSide), 0, gripEdge, theme.White, theme.Black)
		}
	}
	x, y := (r.Min.X+r.Max.X)/2, r.Min.Y-int(notebook.TurnerUp*g.Scale)
	area.Fill(image.Rect(x, y, x+gripEdge, r.Min.Y), theme.Black)
	area.Disc(float64(x), float64(y), gripRound, theme.Black)
	area.Disc(float64(x), float64(y), gripRound-gripEdge, theme.White)
	area.Row(row, selectWide, buttonApart, selectActs...)
	s.Spots, s.Cut = area.Spots, area.Cut
}

// Pastes reports whether the Paste button shows: something is copied, the pen
// selects and no choices are open.
func Pastes(n *notebook.Notebook, l Look) bool {
	return n.Pastes() && n.Tools().Tool == notebook.Selects && l.Open == Shut
}
