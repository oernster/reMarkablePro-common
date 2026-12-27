package atlas

import (
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Charted is where a chart goes: its box with the place of its title; the names of its scales
// stand outside the box.
type Charted struct {
	Title Column
	Box   image.Rectangle
}

// Scales are those of a chart that is drawn: where its box is and what it runs over.
type Scales struct {
	Box        image.Rectangle
	Across, Up atlas.Scale
}

// To is where a point of the chart stands.
func (c Scales) To(p [2]float64) [2]float64 {
	part := func(v float64, s atlas.Scale) float64 { return (v - s.From) / (s.To - s.From) }
	return [2]float64{
		float64(c.Box.Min.X) + part(p[0], c.Across)*float64(c.Box.Dx()),
		float64(c.Box.Max.Y) - part(p[1], c.Up)*float64(c.Box.Dy()),
	}
}

// Along is where the points of a line stand.
func (c Scales) Along(line ...[2]float64) (out [][2]float64) {
	for _, p := range line {
		out = append(out, c.To(p))
	}
	return out
}

// Scaled draws the box of a chart with a fine line at each mark of its scales.
func (s *Sheet) Scaled(c Scales) {
	const grid, frame, down, aside, drop = 2, 4, 42, 14, 12
	for _, m := range c.Across.Marks {
		x := int(c.To([2]float64{m.At, c.Up.From})[0])
		s.Fill(image.Rect(x-grid/2, c.Box.Min.Y, x+grid/2, c.Box.Max.Y), theme.Line)
		s.Say(m.Label, image.Pt(x, c.Box.Max.Y+down), AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range c.Up.Marks {
		y := int(c.To([2]float64{c.Across.From, m.At})[1])
		s.Fill(image.Rect(c.Box.Min.X, y-grid/2, c.Box.Max.X, y+grid/2), theme.Line)
		s.Shrunk(m.Label, image.Pt(c.Box.Min.X-aside, y+drop), c.Box.Min.X-aside-aside/2, canvas.Sans, canvas.End, AxisPx, LeastPx)
	}
	s.Outline(c.Box, frame, theme.Black)
}

// Spotted draws a point of a chart or a drawing.
func (s *Sheet) Spotted(at [2]float64, own bool) image.Rectangle {
	const radius, edge = 17, 5
	col := theme.Other
	if own {
		col = theme.Own
	}
	s.Disc(at[0], at[1], radius+edge/2, theme.Black)
	s.Disc(at[0], at[1], radius-edge/2, col)
	return canvas.CircleBox(at[0], at[1], radius)
}

// besidePoint are the places for what a point says, the best first.
var besidePoint = []Beside{
	{24, -28, canvas.Start}, {0, -34, canvas.Middle}, {-28, -20, canvas.End}, {28, 48, canvas.Start}, {0, 60, canvas.Middle}, {30, 12, canvas.Start}, {-30, 12, canvas.End},
}

// Chart draws a curve over its scales, where it ends and the points on it, each with what it says.
func (s *Sheet) Chart(of atlas.Chart, at Charted) {
	const (
		titlePx, whole, broken = 36, 8, 5
		on, off                = 18, 14
		wordsPx, inside        = 32, 6
		aside, top, foot       = 14, 48, 24
	)
	c := Scales{at.Box, of.Across, of.Up}
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, titlePx, LeastPx)
	s.Scaled(c)
	line := c.Along(of.Curve...)
	crowd := &Crowd{Room: at.Box.Inset(inside), Lines: [][][2]float64{line}}
	if of.Edge.Words != "" {
		edge := c.Along([2]float64{of.Edge.At, of.Up.To}, [2]float64{of.Edge.At, of.Up.From})
		s.Dashed(edge, broken, Dashes{On: on, Off: off}, theme.Own)
		crowd.Lines = append(crowd.Lines, edge)
	}
	screens.Strokes(s.Canvas, theme.Black, whole, line)
	for i := len(of.Points) - 1; i >= 0; i-- { // the reader's own over the others
		p := of.Points[i]
		where := c.To(p.At)
		crowd.Points = append(crowd.Points, where)
		crowd.Taken = append(crowd.Taken, s.Spotted(where, p.Own))
	}
	for _, p := range of.Points {
		s.Beside(crowd, p.Says, c.To(p.At), KeyPx, canvas.SansBold, besidePoint...)
	}
	if of.Edge.Words != "" {
		high := at.Box.Dy()
		crowd.Points = nil // these words are of a line and not of a point
		s.Beside(crowd, of.Edge.Words, c.To([2]float64{of.Edge.At, of.Up.To}), wordsPx, canvas.Sans,
			Beside{aside, top, canvas.Start}, Beside{-aside, top, canvas.End}, Beside{aside, high / 2, canvas.Start}, Beside{-aside, high / 2, canvas.End}, Beside{aside, high - foot, canvas.Start}, Beside{-aside, high - foot, canvas.End})
	}
}
