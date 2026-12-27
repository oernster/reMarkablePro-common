package atlas

import (
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Copied draws where the copy of what the reader recorded is, over a button that leads back.
func (s *Sheet) Copied(of atlas.Copied, back Button) {
	const (
		title, where, path, tall, says = 230, 330, 414, 130, 634
		wherePx, wide, narrow          = FigurePx, ReadPx, 48 // narrow is the path's size in portrait
		inside, down, dot, up, indent  = 40, 84, 9, 15, 50
		most, step, apart              = 4, 60, 92
	)
	x, w := s.g.Across()
	s.Shrunk(of.Title, image.Pt(x, title), w, canvas.SansBold, canvas.Start, TitlePx, LabelPx)
	s.Shrunk(of.Where, image.Pt(x, where), w, canvas.Sans, canvas.Start, wherePx, LeastPx)
	box, px := rect(x, path, w, tall), wide
	if !s.g.Wide() {
		px = narrow
	}
	s.Card(box)
	s.Shrunk(of.Path, image.Pt(box.Min.X+inside, box.Min.Y+down), box.Dx()-inside-inside, canvas.SansBold, canvas.Start, px, LeastPx)
	y := says
	for _, words := range of.Says {
		s.Disc(float64(x+dot+dot/2), float64(y-up), dot, theme.Black)
		y = s.Para(words, image.Pt(x+indent, y), w-indent, most, LongPx, step) + apart
	}
	if of.Short != "" {
		s.Warn(of.Short, image.Pt(x, y), w, most)
	}
	s.Pressed(s.g.Along(1), back)
}

// Turned draws arrows at the end of a heading's bar that turn the list under it, act with the page
// as its At, with the page between them; before the first comes the last. It answers what is left
// of the bar: all of it for a list of one page.
func (s *Sheet) Turned(bar image.Rectangle, t Place, act Act) image.Rectangle {
	const across, air, gap, down = 100, 24, 8, 39
	if t.Pages < 2 {
		return bar
	}
	says := s.WidthOf(fmt.Sprintf("%d of %d", t.Pages, t.Pages), KeyPx, canvas.SansBold) + air
	later := rect(bar.Max.X-across, bar.Min.Y, across, bar.Dy())
	earlier := later.Sub(image.Pt(across+says, 0))
	s.Arrow(earlier, -1, true, act, (t.Page+t.Pages-1)%t.Pages)
	s.Arrow(later, 1, true, act, (t.Page+1)%t.Pages)
	s.Label(fmt.Sprintf("%d of %d", t.Page+1, t.Pages), image.Pt((earlier.Max.X+later.Min.X)/2, bar.Min.Y+down), says-gap, KeyPx, canvas.SansBold, canvas.Middle)
	bar.Max.X = earlier.Min.X - gap
	return bar
}
