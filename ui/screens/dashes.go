package screens

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
)

// Dashes are how long each is and the space after it.
type Dashes struct{ On, Off float64 }

// Dashed draws a line in dashes that run on round its corners.
func Dashed(c canvas.Canvas, line [][2]float64, width float64, d Dashes, col color.Color) {
	along := 0.0 // from the start of the dash or space it is in
	drawing, piece := true, [][2]float64{}
	if len(line) > 0 {
		piece = append(piece, line[0])
	}
	flush := func() {
		if len(piece) > 1 {
			Strokes(c, col, width, piece)
		}
		piece = nil
	}
	for i := 1; i < len(line); i++ {
		from, to := line[i-1], line[i]
		for {
			left, long := math.Hypot(to[0]-from[0], to[1]-from[1]), d.On
			if !drawing {
				long = d.Off
			}
			if !(along+left >= long) { // a point that is no number ends the line too
				along += left
				if drawing {
					piece = append(piece, to)
				}
				break
			}
			part := (long - along) / left
			from = [2]float64{from[0] + part*(to[0]-from[0]), from[1] + part*(to[1]-from[1])}
			if drawing {
				piece = append(piece, from)
				flush()
			} else {
				piece = [][2]float64{from}
			}
			drawing, along = !drawing, 0
		}
	}
	flush()
}

// Dot marks a place on a drawing: a disc with an edge of another colour.
func Dot(c canvas.Canvas, at [2]float64, radius, edge float64, col, round color.Color) {
	c.Disc(at[0], at[1], radius, round)
	c.Disc(at[0], at[1], radius-edge, col)
}
