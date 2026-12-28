package atlas

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// The dots on a line of time: how far that of one and that of several reach inside their edge.
const (
	dotRound     = 13
	severalRound = 17
	dotEdge      = 4
)

// Dotted marks some years on a line of time at the height y, each with a dot; those whose dots would
// lie on one another have one along them all with their number.
func (s *Sheet) Dotted(d Dated, p dates.Pace, years []int, y int) {
	across := make([]float64, len(years))
	for i, year := range years {
		across[i] = d.at(p, year)
	}
	s.dotted(across, y, false)
}

// DotKey draws the dots of a key, that of one about one and that of several about several.
func (s *Sheet) DotKey(one, several image.Point) {
	const fewest = 2
	s.disced(float64(one.X), float64(one.Y), dotRound)
	s.counted(float64(several.X), float64(several.X), several.Y, strconv.Itoa(fewest))
}

// dotted marks what stands at the places across, at the height y: each with a dot; those whose dots
// would lie on one another with one along them all that has their number, which a plain one has not.
func (s *Sheet) dotted(across []float64, y int, plain bool) {
	const apart = 2 * (severalRound + dotEdge)
	slices.Sort(across)
	for len(across) > 0 {
		n := 1
		for n < len(across) && across[n]-across[n-1] < apart {
			n++
		}
		switch {
		case n == 1:
			s.disced(across[0], float64(y), dotRound)
		case plain:
			s.counted(across[0], across[n-1], y, "")
		default:
			s.counted(across[0], across[n-1], y, strconv.Itoa(n))
		}
		across = across[n:]
	}
}

// counted draws the dot of several, which stand from left to right, with their number in it.
func (s *Sheet) counted(left, right float64, y int, number string) {
	for _, part := range []struct {
		round int
		ink   color.RGBA
	}{{severalRound + dotEdge, theme.Black}, {severalRound, theme.Yellow}} {
		s.Disc(left, float64(y), float64(part.round), part.ink)
		s.Disc(right, float64(y), float64(part.round), part.ink)
		s.Fill(image.Rect(int(math.Round(left)), y-part.round, int(math.Round(right)), y+part.round), part.ink)
	}
	middle := image.Pt(int(math.Round((left+right)/2)), y+screens.LabelDrop(LeastPx))
	s.Say(number, middle, LeastPx, canvas.SansBold, theme.Black, canvas.Middle)
}
