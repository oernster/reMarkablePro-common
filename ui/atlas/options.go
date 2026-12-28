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
	return OptionsOf(x, y, w, across, rows, OptionTall, OptionGap)
}

// OptionsOf are so many rows of them, each so tall and so far from the next, for a page that has no
// room for the usual ones.
func OptionsOf(x, y, w, across, rows, tall, apart int) Options {
	return Options{
		Bar: rect(x, y, w, HeadBar),
		Of:  Grid(rect(x, y+HeadBar+apart, w, rows*(tall+apart)-apart), across, rows, apart),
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
// A name too long for one line stands on two or on as many as a taller place holds; one that is
// too long for those stands closer to the edge and to a smaller number.
func (s *Sheet) Option(r image.Rectangle, o atlas.Option, act Act) {
	const (
		edge      = 3
		near, few = 34, 2 // from line to line of a long name; how many it may have in any place
	)
	type set struct{ inside, apart, countPx int }
	loose, tight := set{16, 12, AxisPx + 2}, set{13, 7, AxisPx}
	paper, ink := theme.White, theme.Black
	if o.On {
		paper, ink = ink, paper
	}
	s.Panel(r, 0, edge, paper, theme.Black)
	y, count := r.Min.Y+r.Dy()/2, ""
	if o.Count != atlas.NoCount {
		count = atlas.Count(o.Count)
	}
	var lines []string
	var px int
	named := func(as set) (fits bool) {
		room := r.Dx() - as.inside - as.inside
		if count != "" {
			room -= s.WidthOf(count, as.countPx, canvas.Sans) + as.apart
		}
		px = s.Fitting(o.Name, room, canvas.SansBold, SmallPx, LeastPx)
		lines = s.Broken(o.Name, room, px, canvas.SansBold)
		return len(lines) <= max(few, r.Dy()/near) && !slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, px, canvas.SansBold) > room })
	}
	at := loose
	if !named(at) {
		if at = tight; !named(at) {
			s.Cut = append(s.Cut, o.Name)
		}
	}
	s.Say(count, image.Pt(r.Max.X-at.inside, y+screens.LabelDrop(at.countPx)), at.countPx, canvas.Sans, ink, canvas.End)
	for i, l := range lines {
		s.Say(l, image.Pt(r.Min.X+at.inside, y+screens.LabelDrop(px)+(i+i+1-len(lines))*near/2), px, canvas.SansBold, ink, canvas.Start)
	}
	s.Spot(r, act, o.At)
}
