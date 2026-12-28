package atlas

import (
	"image"
	"image/color"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// How a raised figure is drawn: as an ordinary one, smaller and higher, since the
// raised letters of the fonts cannot be read on the panel at this size.
const (
	raisedPart = 0.66
	raisedUp   = 0.36
)

// span is part of a line, all of it raised or none of it.
type span struct {
	text   string
	raised bool
}

func spans(words string) (out []span) {
	for _, r := range words {
		plain, up := figures.Standing(r)
		if last := len(out) - 1; last >= 0 && out[last].raised == up {
			out[last].text += string(plain)
		} else {
			out = append(out, span{string(plain), up})
		}
	}
	return out
}

func (p span) px(px int) int {
	if p.raised {
		return max(LeastPx, int(raisedPart*float64(px)))
	}
	return px
}

// WidthOf is how wide a line is with its raised figures drawn as Say does.
func (s *Sheet) WidthOf(words string, px int, st canvas.Style) (w int) {
	for _, p := range spans(words) {
		w += s.StyledWidth(p.text, p.px(px), st)
	}
	return w
}

// Say draws one line of any colour; it answers where it ends.
func (s *Sheet) Say(words string, at image.Point, px int, st canvas.Style, col color.Color, a canvas.Anchor) int {
	x := at.X
	switch a {
	case canvas.Middle:
		x -= s.WidthOf(words, px, st) / 2
	case canvas.End:
		x -= s.WidthOf(words, px, st)
	}
	for _, p := range spans(words) {
		y := at.Y
		if p.raised {
			y -= int(raisedUp * float64(px))
		}
		s.StyledText(p.text, x, y, p.px(px), st, col, canvas.Start)
		x += s.StyledWidth(p.text, p.px(px), st)
	}
	return x
}

// Label draws one black line and tells when room does not hold it.
func (s *Sheet) Label(words string, at image.Point, room, px int, st canvas.Style, a canvas.Anchor) int {
	if s.WidthOf(words, px, st) > room {
		s.Cut = append(s.Cut, words)
	}
	return s.Say(words, at, px, st, theme.Black, a)
}

// Fitting is the largest size from one to another at which room holds a line; the
// last when none does.
func (s *Sheet) Fitting(words string, room int, st canvas.Style, from, to int) int {
	for from > to && s.WidthOf(words, from, st) > room {
		from--
	}
	return from
}

// Shrunk is Label at the largest size that fits.
func (s *Sheet) Shrunk(words string, at image.Point, room int, st canvas.Style, a canvas.Anchor, from, to int) int {
	return s.Label(words, at, room, s.Fitting(words, room, st, from, to), st, a)
}

// Broken is words in lines no longer than room.
func (s *Sheet) Broken(words string, room, px int, st canvas.Style) (lines []string) {
	row := ""
	for _, w := range strings.Fields(words) {
		longer := strings.TrimSpace(row + " " + w)
		if row != "" && s.WidthOf(longer, px, st) > room {
			lines = append(lines, row)
			longer = w
		}
		row = longer
	}
	return append(lines, row)
}

// Para draws a passage in at most most lines; it answers the next baseline.
func (s *Sheet) Para(words string, at image.Point, room, most, px, step int) int {
	lines := s.Broken(words, room, px, canvas.Sans)
	if len(lines) > most {
		s.Cut = append(s.Cut, words)
	}
	for _, l := range lines {
		s.Label(l, at, room, px, canvas.Sans, canvas.Start)
		at.Y += step
	}
	return at.Y
}

// Passage is Para in the size of sentences.
func (s *Sheet) Passage(words string, at image.Point, room, most int) int {
	return s.Para(words, at, room, most, LongPx, LongStep)
}

// Note is Para in the size of notes.
func (s *Sheet) Note(words string, at image.Point, room, most, px int) int {
	const step = 6 // more than the size
	return s.Para(words, at, room, most, px, px+step)
}

// Warn says something in the colour of notes, in at most most lines of room.
func (s *Sheet) Warn(words string, at image.Point, room, most int) {
	const px, step = SmallPx, 50
	s.Fit(words, room, most, px, canvas.SansBold)
	for _, l := range s.Wrapped(words, room, most, px, canvas.SansBold) {
		s.SolidText(l, at.X, at.Y, px, canvas.SansBold, theme.Note, canvas.Start)
		at.Y += step
	}
}

// The sizes a button's label may have.
const (
	pressPx = FigurePx
	leastPx = LongPx
)

// Press draws a button that asks for act, saying the first of labels that fits.
func (s *Sheet) Press(r image.Rectangle, act Act, at int, labels ...string) {
	const inside = 15
	room := r.Dx() - inside - inside
	for i, l := range labels {
		px := s.Fitting(l, room, canvas.SansBold, pressPx, leastPx)
		if s.WidthOf(l, px, canvas.SansBold) <= room {
			screens.Button(s.Canvas, r, l, px)
			break
		}
		if i == len(labels)-1 {
			s.Cut = append(s.Cut, l)
		}
	}
	s.Spot(r, act, at)
}

// ReadIt draws the button that opens the article; in its place what came of asking
// for it, when something did.
func (s *Sheet) ReadIt(r image.Rectangle, says string) {
	if says == "" {
		s.Press(r, Read, 0, "Read about it", "Read")
		return
	}
	const inside, apart, most = 8, 4, 2 // apart is between lines, over their size
	screens.Boxed(s.Canvas, r, screens.ButtonEdge)
	px, room := AxisPx, r.Dx()-inside-inside
	lines := s.Broken(says, room, px, canvas.SansBold)
	if len(lines) > most { // a narrow button has smaller words and one line more
		px = LeastPx
		lines = s.Broken(says, room, px, canvas.SansBold)
	}
	step := px + apart
	if len(lines)*step > r.Dy() {
		s.Cut = append(s.Cut, says)
	}
	y := r.Min.Y + r.Dy()/2 - (len(lines)-1)*step/2 + screens.LabelDrop(px)
	for _, l := range lines {
		s.SolidText(l, r.Min.X+r.Dx()/2, y, px, canvas.SansBold, theme.Note, canvas.Middle)
		y += step
	}
	s.Spot(r, Read, 0)
}

// Rows draws figures from the baseline y, step apart or as near as limit asks, a
// thin line under each. A figure that cannot stand beside its name goes under it. It answers
// where the last of those lines is.
func (s *Sheet) Rows(all []atlas.Row, c Column, y, step, limit, px int) int {
	const least, down = 46, 22 // the closest two may be; the line under one
	if len(all) == 0 {
		return y
	}
	lines, under := 0, make([]bool, len(all))
	for i, r := range all {
		under[i] = !s.beside(r, c.Room, px)
		lines++
		if under[i] {
			lines++
		}
	}
	step = min(step, (limit-down-y)/max(1, lines-1))
	if step < least {
		s.Cut = append(s.Cut, "the figures from "+all[0].Label)
	}
	rule := min(down, step-px)
	for i, r := range all {
		s.name(r, image.Pt(c.X, y), c.Room, px)
		if under[i] {
			y += step
			s.Shrunk(r.Value, image.Pt(c.X+c.Room, y), c.Room, canvas.SansBold, canvas.End, px, LeastPx)
		} else {
			value, size := s.value(r, c.Room, px)
			s.Say(value, image.Pt(c.X+c.Room, y), size, canvas.SansBold, theme.Black, canvas.End)
		}
		s.Fill(image.Rect(c.X, y+rule, c.X+c.Room, y+rule+2), theme.Line)
		y += step
	}
	return y - step + rule
}

// Beside a figure's name: its note and the least space to the figure.
const (
	notePx  = AppNamePx
	toNote  = 16
	toValue = 24
)

// name draws a row's name with its note after it.
func (s *Sheet) name(r atlas.Row, at image.Point, room, px int) {
	end := s.Shrunk(r.Label, at, room, canvas.Sans, canvas.Start, px, AxisPx)
	if r.Note != "" {
		at.X = end + toNote
		s.Say(r.Note, at, notePx, canvas.Sans, theme.Black, canvas.Start)
	}
}

// left is what a row's name leaves of room.
func (s *Sheet) left(r atlas.Row, room, px int) int {
	room -= s.WidthOf(r.Label, px, canvas.Sans) + toValue
	if r.Note != "" {
		room -= toNote + s.WidthOf(r.Note, notePx, canvas.Sans)
	}
	return room
}

// value is as much of a row's figure as stands beside its name with the size it
// has there.
func (s *Sheet) value(r atlas.Row, room, px int) (string, int) {
	left := s.left(r, room, px)
	for _, v := range []string{r.Value, r.Short} {
		if size := s.Fitting(v, left, canvas.SansBold, px, min(px, LabelPx)); s.WidthOf(v, size, canvas.SansBold) <= left {
			return v, size
		}
	}
	return r.Short, s.Fitting(r.Short, left, canvas.SansBold, px, AxisPx)
}

func (s *Sheet) beside(r atlas.Row, room, px int) bool {
	v, size := s.value(r, room, px)
	return s.WidthOf(v, size, canvas.SansBold) <= s.left(r, room, px)
}

// Swatch draws a key's colour with a letter in it; it answers where its words
// start.
func (s *Sheet) Swatch(x, baseline int, col color.RGBA, letter string) int {
	const w, h, up, edge, to = 44, 42, 35, 3, 60
	s.Panel(screens.Rect(x, baseline-up, w, h), 0, edge, col, theme.Black)
	s.StyledText(letter, x+w/2, baseline-1, notePx, canvas.SansBold, theme.On(col), canvas.Middle)
	return x + to
}

// Outline draws a line of one width along the inside and outside of r's edge.
func (s *Sheet) Outline(r image.Rectangle, width int, col color.Color) {
	out, in := r.Inset(-width/2), r.Inset(width/2)
	s.Fill(image.Rect(out.Min.X, out.Min.Y, out.Max.X, in.Min.Y), col)
	s.Fill(image.Rect(out.Min.X, in.Max.Y, out.Max.X, out.Max.Y), col)
	s.Fill(image.Rect(out.Min.X, in.Min.Y, in.Min.X, in.Max.Y), col)
	s.Fill(image.Rect(in.Max.X, in.Min.Y, out.Max.X, in.Max.Y), col)
}

// Ringed marks the cell chosen so that it shows on any colour.
func (s *Sheet) Ringed(r image.Rectangle) {
	const wide, inside = 14, 4
	s.Outline(r, wide, theme.Black)
	s.Outline(r, inside, theme.White)
}

// Box draws a cell of one colour with a thin edge.
func (s *Sheet) Box(r image.Rectangle, col color.RGBA) {
	s.Fill(r, theme.Edge(col))
	s.Fill(r.Inset(1), col)
}

// Haloed draws a line with a white edge, so that it reads on any colour.
func (s *Sheet) Haloed(words string, at image.Point, px int, st canvas.Style, a canvas.Anchor) {
	const edge = 4
	for dx := -edge; dx <= edge; dx += edge {
		for dy := -edge; dy <= edge; dy += edge {
			s.Say(words, at.Add(image.Pt(dx, dy)), px, st, theme.White, a)
		}
	}
	s.Say(words, at, px, st, theme.Black, a)
}

// Opened are the labels of a button that opens a thing, by its name or in short.
func Opened(before, name, symbol string) []string {
	return []string{strings.TrimSpace(before + " " + name), strings.TrimSpace(before + " " + symbol)}
}
