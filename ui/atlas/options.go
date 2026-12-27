package atlas

import (
	"image"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Options are the places of some choices under their heading.
type Options struct {
	Bar image.Rectangle
	Of  []image.Rectangle
}

// The sizes of the choices.
const (
	OptionTall, OptionGap = 84, 14
	optionSets            = 8 // from the foot of some choices to the next heading
)

// OptionsFrom are so many rows of them from the top of a box.
func OptionsFrom(x, y, w, across, rows int) Options {
	return Options{
		Bar: rect(x, y, w, HeadBar),
		Of:  Grid(rect(x, y+HeadBar+OptionGap, w, rows*(OptionTall+OptionGap)-OptionGap), across, rows, OptionGap),
	}
}

// Next is where what stands under some choices starts.
func (o Options) Next() int { return o.Of[len(o.Of)-1].Max.Y + OptionGap + optionSets }

// Options draws some choices under their heading.
func (s *Sheet) Options(title string, at Options, of []atlas.Option, act Act) {
	s.Barred(at.Bar, title)
	for i, o := range of {
		s.Option(at.Of[i], o, act)
	}
}

// Option draws one choice with how many things it lists; one that is chosen is white on black.
// A name too long for one line stands on two.
func (s *Sheet) Option(r image.Rectangle, o atlas.Option, act Act) {
	const (
		inside, apart, edge, countPx = 16, 12, 3, AxisPx + 2
		near, most                   = 34, 2 // from line to line of a long name; how many it may have
	)
	paper, ink := theme.White, theme.Black
	if o.On {
		paper, ink = ink, paper
	}
	s.Panel(r, 0, edge, paper, theme.Black)
	room, y := r.Dx()-inside-inside, r.Min.Y+r.Dy()/2
	if o.Count != atlas.NoCount {
		count := atlas.Count(o.Count)
		room -= s.WidthOf(count, countPx, canvas.Sans) + apart
		s.Say(count, image.Pt(r.Max.X-inside, y+screens.LabelDrop(countPx)), countPx, canvas.Sans, ink, canvas.End)
	}
	px := s.Fitting(o.Name, room, canvas.SansBold, SmallPx, LeastPx)
	lines := s.Broken(o.Name, room, px, canvas.SansBold)
	if len(lines) > most || slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, px, canvas.SansBold) > room }) {
		s.Cut = append(s.Cut, o.Name)
	}
	for i, l := range lines {
		s.Say(l, image.Pt(r.Min.X+inside, y+screens.LabelDrop(px)+(i+i+1-len(lines))*near/2), px, canvas.SansBold, ink, canvas.Start)
	}
	s.Spot(r, act, o.At)
}
