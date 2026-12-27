package atlas

import (
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
)

// Asks is what a place asks for: an act and what it is of.
type Asks struct {
	Act Act
	At  int
}

// Stepper draws a figure between the arrows that change it, a smaller line under it where it
// has one.
func (s *Sheet) Stepper(r image.Rectangle, of atlas.Stepper, less, more Asks) {
	const (
		arrow, room                    = 96, 8 // room is what is left free beside an arrow
		labelDown, sizeDown, underDown = 32, 76, 110
	)
	left, right := Ends(r, arrow)
	s.Arrow(left, -1, of.Less, less.Act, less.At)
	s.Arrow(right, 1, of.More, more.Act, more.At)
	mid, wide := r.Min.X+r.Dx()/2, r.Dx()-2*(arrow+room)
	line := func(words string, down int, st canvas.Style, from, to int) {
		s.Shrunk(words, image.Pt(mid, r.Min.Y+down), wide, st, canvas.Middle, from, to)
	}
	line(of.Label, labelDown, canvas.Sans, AppNamePx, LeastPx)
	line(of.Value, sizeDown, canvas.SansBold, LabelPx, AxisPx)
	if of.Under != "" {
		line(of.Under, underDown, canvas.Sans, LeastPx, LeastPx)
	}
}
