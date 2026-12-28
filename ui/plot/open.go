package plot

import (
	"image"
	"math"

	"remarkablepro-common/domain/geography"
)

// Follow is an open line through corners as f draws them with its corner at
// origin, such as a road.
func Follow(corners []geography.Point, f geography.Frame, origin image.Point) Line {
	line := make(Line, 0, len(corners))
	for i, c := range corners {
		x, y := f.Corner(c)
		d := Dot{X: float32(x) + float32(origin.X), Y: float32(y) + float32(origin.Y)}
		if len(line) > 0 && line[len(line)-1].Near(d, nearest) && i < len(corners)-1 {
			continue
		}
		line = append(line, d)
	}
	return line
}

// Dashes are a line cut into dashes of on pixels with off between them, which
// run on round its corners. One with no space between them is whole.
func (l Line) Dashes(on, off float32) (out []Line) {
	if off <= 0 || on <= 0 || len(l) == 0 {
		return []Line{l}
	}
	piece, left := Line{l[0]}, on // left is what the dash or the space still takes
	drawing := true
	for i, to := range l[1:] {
		from := l[i]
		for {
			long := float32(math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)))
			if !(long >= left) { // a corner that is no number ends the line's stretch too
				left -= long
				break
			}
			part := left / long
			from = Dot{X: from.X + part*(to.X-from.X), Y: from.Y + part*(to.Y-from.Y)}
			if drawing {
				out = append(out, append(piece, from))
				left = off
			} else {
				piece, left = Line{from}, on
			}
			drawing = !drawing
		}
		if drawing {
			piece = append(piece, to)
		}
	}
	if drawing && len(piece) > 1 {
		out = append(out, piece)
	}
	return out
}

// Trail inks an open line, width pixels wide with round joints and ends, for
// the next Paint.
func (b *Band) Trail(l Line, width float32) {
	for i := 1; i < len(l); i++ {
		b.stroke(l[i-1], l[i], width/2)
	}
}
