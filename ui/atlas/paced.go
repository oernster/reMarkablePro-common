package atlas

import (
	"image"
	"math"
	"strconv"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Dated is where a line of time that changes its pace runs: over Box, which its steps cross. The
// pace is written on the baseline StepY, the years just over the box.
type Dated struct {
	StepY int
	Box   image.Rectangle
}

// at is how far across a year stands.
func (d Dated) at(p dates.Pace, year int) float64 {
	return float64(d.Box.Min.X) + p.At(year)*float64(d.Box.Dx())
}

// yearly is a year as the ends of the line write it.
func yearly(year int) string {
	const short = 1000 // a year before this one may be of either era
	switch {
	case year < 0:
		return strconv.Itoa(-year) + " BC"
	case year < short:
		return "AD " + strconv.Itoa(year)
	}
	return strconv.Itoa(year)
}

// Paced draws what lies behind a line of time: its pace over each part, the years at the ends of
// each and a fine line at every step.
func (s *Sheet) Paced(d Dated, p dates.Pace) {
	const up, over, px, fine, bold = 14, 6, LeastPx, 2, 5
	top, foot, yearY := float64(d.Box.Min.Y), float64(d.Box.Max.Y), d.Box.Min.Y-up
	left := float64(d.Box.Min.X)
	for i, part := range p {
		right := d.at(p, part.To)
		s.Label(strconv.Itoa(part.Step)+" years", image.Pt(int(left+right)/2, d.StepY), int(right-left), px, canvas.Sans, canvas.Middle)
		for v := part.From + part.Step; v < part.To; v += part.Step {
			s.Line(d.at(p, v), top, d.at(p, v), foot, fine, theme.Line)
		}
		stands := canvas.Middle
		if i == 0 {
			stands = canvas.Start
		} else {
			s.Line(left, top-over, left, foot, bold, theme.Black)
		}
		s.Say(yearly(part.From), image.Pt(int(left), yearY), px, canvas.SansBold, theme.Black, stands)
		if i == len(p)-1 {
			s.Say(yearly(part.To), image.Pt(d.Box.Max.X, yearY), px, canvas.SansBold, theme.Black, canvas.End)
		}
		left = right
	}
}

// Marked draws a line of time at the height y with a mark for each of some years, wide across
// and reach up and down.
func (s *Sheet) Marked(d Dated, p dates.Pace, years []int, y, reach, wide int) {
	const line, air = 4, 8
	s.Line(float64(d.Box.Min.X), float64(y), float64(d.Box.Max.X+air), float64(y), line, theme.Black)
	for _, v := range years {
		left := int(math.Round(d.at(p, v) - float64(wide)/2))
		s.Fill(image.Rect(left, y-reach, left+wide, y+reach), theme.Red)
	}
}

// Disced marks one year on a line of time with a disc, which its shape tells from the marks.
func (s *Sheet) Disced(d Dated, p dates.Pace, year, y, round int) {
	s.disced(d.at(p, year), float64(y), float64(round))
}

func (s *Sheet) disced(x, y, round float64) {
	const edge = 4
	s.Disc(x, y, round, theme.Yellow)
	s.Ring(x, y, round+edge/2, edge, theme.Black)
}
