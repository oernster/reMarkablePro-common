package atlas

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Way is how an arrow along a line of points is drawn: so thick, its head so long, in a colour
// with a black edge, so that it is seen on any ground.
type Way struct {
	Thick, Head float64
	Fill        color.Color
}

// Way draws one. The head stands at the last point, turned as the line comes to it.
func (s *Sheet) Way(line [][2]float64, of Way) {
	const (
		edge, headEdge = 8, 7    // round the line; round its head
		wing, into     = .55, .9 // half the head's width by its length; how far the line goes under it
	)
	tip, rest := line[len(line)-1], line[:len(line)-1:len(line)-1]
	far := func(p [2]float64) float64 { return math.Hypot(tip[0]-p[0], tip[1]-p[1]) }
	for len(rest) > 1 && far(rest[len(rest)-1]) < of.Head*into {
		rest = rest[:len(rest)-1]
	}
	last := rest[len(rest)-1]
	long := far(last)
	x, y := (tip[0]-last[0])/long, (tip[1]-last[1])/long
	if under := of.Head * into; long > under {
		rest = append(rest, [2]float64{tip[0] - x*under, tip[1] - y*under})
	}
	base, half := [2]float64{tip[0] - x*of.Head, tip[1] - y*of.Head}, of.Head*wing
	head := [][2]float64{tip, {base[0] - y*half, base[1] + x*half}, {base[0] + y*half, base[1] - x*half}}
	screens.Strokes(s.Canvas, theme.Black, of.Thick+edge, rest)
	s.Polygon(head, of.Fill)
	s.Round(head, headEdge)
	screens.Strokes(s.Canvas, of.Fill, of.Thick, rest)
	s.Polygon(head, of.Fill)
}

// NumberReach is how far a numbered disc reaches from its middle.
const NumberReach = 27

// Numbered draws a part's number in a disc.
func (s *Sheet) Numbered(at image.Point, n int) {
	const edge, twoFigures = 4, 10
	px := AxisPx
	if n >= twoFigures {
		px = LeastPx
	}
	x, y := float64(at.X), float64(at.Y)
	s.Disc(x, y, NumberReach, theme.Black)
	s.Disc(x, y, NumberReach-edge, theme.White)
	s.Say(strconv.Itoa(n), at.Add(image.Pt(0, screens.LabelDrop(px))), px, canvas.SansBold, theme.Black, canvas.Middle)
}
