package atlas

import (
	"image/color"

	"remarkablepro-common/ui/screens"
)

// Dashes are how long each of a line's is and the space after it.
type Dashes = screens.Dashes

// Dashed draws a line in dashes that run on round its corners.
func (s *Sheet) Dashed(line [][2]float64, width float64, d Dashes, col color.Color) {
	screens.Dashed(s.Canvas, line, width, d, col)
}
