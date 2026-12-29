package leaf

import (
	"image"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// A front page may have one tile more than its grid holds. Beside one thing of the day that box gives up a part of
// itself; under two of them the tile is a strip as wide as the grid.

// givenUp is the place that the thing of the day gives up: the lowest row of its column beside the tiles, the last
// column of its row over them. rest is what is left of its box.
func givenUp(day, tiles image.Rectangle, across, down, apart int, wide bool) (rest, given image.Rectangle) {
	last := atlas.Grid(tiles, across, down, apart)[across*down-1]
	rest, given = day, day
	if wide {
		given.Min.Y, given.Max.Y = last.Min.Y, last.Max.Y
		rest.Max.Y = given.Min.Y - apart
		return rest, given
	}
	given.Min.X = last.Min.X
	rest.Max.X = given.Min.X - apart
	return rest, given
}

// stripHigh is how high the strip under the grid is.
const stripHigh = 164

// strip draws a subject's tile as wide as the grid and low: its name and its count at the left, its drawing at the right.
func (s *setter) strip(t leaves.Tile, box image.Rectangle, i int) {
	const (
		side, over        = 24, 18
		words             = .42 // of the width
		nameDown, countUp = 76, 38
		namePx, countPx   = 50, 36
	)
	s.Outline(box, screens.ButtonEdge, theme.Black)
	x, room := float64(box.Min.X+side), float64(box.Dx())*words
	s.fit(t.Name, x, float64(box.Min.Y+nameDown), room, namePx, atlas.LeastPx, leaves.Bold, leaves.Start, theme.Black)
	s.fit(t.Count, x, float64(box.Max.Y-countUp), room, countPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
	from := x + room + side
	s.marks(t.Draw, from, float64(box.Min.Y+over), float64(box.Max.X-side)-from, float64(box.Dy()-over-over))
	s.Spot(box, atlas.Open, i)
}
