package atlas

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Linked draws a place a tap leads to: outlined, with a sign that it leads on. A label with no
// room on one line has two.
func (s *Sheet) Linked(r image.Rectangle, label string, act Act, at int) {
	const inside, sign, reach, thick = 20, 38, 14, 5
	s.Card(r)
	mid := r.Min.Y + r.Dy()/2
	room := r.Dx() - inside - sign - inside
	if px := s.Fitting(label, room, canvas.Sans, KeyPx, LeastPx); s.WidthOf(label, px, canvas.Sans) <= room {
		s.Say(label, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(px)), px, canvas.Sans, theme.Black, canvas.Start)
	} else {
		s.InTwo(label, image.Pt(r.Min.X+inside, mid), room, px, canvas.Sans, canvas.Start)
	}
	tip := [2]float64{float64(r.Max.X - sign + reach + reach/2), float64(mid)}
	for _, side := range []float64{-reach, reach} {
		s.Line(tip[0]-reach, tip[1]+side, tip[0], tip[1], thick, theme.Black)
	}
	s.Spot(r, act, at)
}
