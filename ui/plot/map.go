package plot

import (
	"image"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// nearest is how far a corner lies from the last one drawn, counted along
// both sides, before it is drawn too: closer ones change nothing that shows.
const nearest = 1

// Trace is the rings numbered of as f draws them with its corner at origin,
// those out of view left out.
func Trace(rings geography.Rings, of []int, f geography.Frame, origin image.Point) Shape {
	view := f.Box()
	var out Shape
	for _, n := range of {
		r := rings[n]
		if !view.Meets(r.Box) {
			continue
		}
		line := make(Line, 0, len(r.Corners))
		for _, c := range r.Corners {
			x, y := f.Corner(c)
			d := Dot{X: float32(x) + float32(origin.X), Y: float32(y) + float32(origin.Y)}
			if len(line) > 0 && line[len(line)-1].Near(d, nearest) {
				continue
			}
			line = append(line, d)
		}
		out = append(out, line)
	}
	return out
}

// Mark draws the mark of a place on the map that f draws in panel, when all of
// the mark is in view.
func Mark(c canvas.Canvas, p geography.Place, f geography.Frame, panel image.Rectangle) {
	const outer, edge, dot = 24, 8, 6
	x, y := f.Pixel(p)
	at := image.Pt(int(x), int(y)).Add(panel.Min)
	if !at.In(panel.Inset(outer)) {
		return
	}
	c.Disc(float64(at.X), float64(at.Y), outer, theme.Black)
	c.Disc(float64(at.X), float64(at.Y), outer-edge, theme.White)
	c.Disc(float64(at.X), float64(at.Y), dot, theme.Black)
}
