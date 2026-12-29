package leaf

import (
	"image"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// twoDays draws the two things of the day of a front page in boxes of one size, one over the other on a wide page and
// side by side on a tall one, lower where a strip takes its room as well. It answers the area that is left for the tiles.
func (s *setter) twoDays(of leaves.Front, area image.Rectangle, wide, strip bool, apart int) image.Rectangle {
	const dayWide, dayTall, dayLow = 560, 640, 516
	all, high := area, dayTall
	if strip {
		high = dayLow
	}
	across, down := 1, 2
	if wide {
		all.Max.X = all.Min.X + dayWide
		area.Min.X = all.Max.X + apart
	} else {
		all.Max.Y = all.Min.Y + high
		area.Min.Y = all.Max.Y + apart
		across, down = down, across
	}
	first := leaves.Day{Heading: of.Heading, Name: of.Name, Under: of.Under, Words: of.Words, Picture: of.Picture, Link: of.Link}
	for i, box := range atlas.Grid(all, across, down, apart) {
		s.halfDay([]leaves.Day{first, of.Second}[i], box)
	}
	return area
}

// halfDay draws one of two things of the day: its photograph over its name.
func (s *setter) halfDay(of leaves.Day, box image.Rectangle) {
	const (
		headPx, namePx, low, inside = 38, 50, 200, 22
		headDown, under, edge       = 48, 66, 16
	)
	s.Outline(box, screens.ButtonEdge, theme.Black)
	x, y, w := float64(box.Min.X+inside), float64(box.Min.Y), float64(box.Dx()-inside-inside)
	s.fit(of.Heading, x+w/2, y+headDown, w, headPx, atlas.LeastPx, leaves.Bold, leaves.Middle, theme.Black)
	s.brief(x, y+under, w, float64(box.Dy())-under-edge, leaves.Say{Words: of.Words}, leaves.Shot{Picture: of.Picture, Low: low, Bare: true, Weight: 1}, leaves.Name{Name: of.Name, Under: of.Under, Px: namePx})
	s.does(box, leaves.To(of.Link))
}
