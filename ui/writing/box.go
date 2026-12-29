package writing

import (
	"image"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Box is where a few words are written by hand on a page of an app's own: its name,
// the buttons to type in it and to clear it beside that and the box beneath. Its ink
// is in the units of the box, so an app gives it the same shape both ways up.
type Box struct {
	Sheet
	Label       image.Point
	Type, Clear image.Rectangle
	Look        BoxLook
}

// BoxLook is how what is in a box is drawn. Typed words are Px large in Most lines at
// most, Step apart; Inside is what is left free at each side, Rule how far from the
// foot the line to write on is and Over how far over that the words stand. One with Lines
// has so many to write on instead, evenly down the box; typed words stand in the middle of it.
type BoxLook struct{ Px, Step, Most, Inside, Rule, Over, Lines int }

// Fill draws what is in the box again as far as part of it shows, inside its edge.
func (b Box) Fill(frame *image.RGBA, fonts *canvas.Fonts, w ink.Words, part image.Rectangle) {
	part = part.Intersect(b.Area.Inset(screens.ButtonEdge))
	if part.Empty() {
		return
	}
	in, look := canvas.Over(fonts, frame.SubImage(part).(*image.RGBA)), b.Look
	in.Fill(part, theme.White)
	left, right := b.Area.Min.X+look.Inside, b.Area.Max.X-look.Inside
	lines := screens.Wrapped(in, w.Typed, right-left, look.Most, look.Px, canvas.Sans)
	last := b.Area.Max.Y - look.Rule - look.Over // the baseline of the last of them
	if look.Lines > 0 {
		last = b.Area.Min.Y + b.Area.Dy()/2 + (len(lines)-1)*look.Step/2 + screens.LabelDrop(look.Px)
	}
	if look.Lines == 0 || w.Typed == "" {
		for _, y := range b.rules() {
			in.Fill(image.Rect(left, y, right, y+1).Intersect(part), theme.Black)
		}
	}
	for i, words := range lines {
		in.StyledText(words, left, last-(len(lines)-1-i)*look.Step, look.Px, canvas.Sans, theme.Black, canvas.Start)
	}
	for _, st := range w.Strokes {
		Ink(in.Img, st, func(p ink.Point) ink.Point { return b.OnScreen(p, false) })
	}
}

// rules are how far down the screen the lines to write on are.
func (b Box) rules() (out []int) {
	const over = 6 // a line stands over the foot of its part of the box by a part in so many
	if b.Look.Lines == 0 {
		return []int{b.Area.Max.Y - b.Look.Rule}
	}
	for i := range b.Look.Lines {
		out = append(out, b.Area.Min.Y+(over*(i+1)-1)*b.Area.Dy()/(over*b.Look.Lines))
	}
	return out
}

// Fitted is how large a unit is drawn in an area so that all of some strokes shows there, no larger than
// a pixel.
func Fitted(strokes []ink.Stroke, area image.Rectangle) float64 {
	b := ink.Covered(strokes)
	by := 1.0
	if b.X1 > 0 {
		by = min(by, float64(area.Dx())/b.X1)
	}
	if b.Y1 > 0 {
		by = min(by, float64(area.Dy())/b.Y1)
	}
	return by
}

// Small draws what of some strokes is within an area of their own units in r, all of it and
// a unit of theirs no larger than most pixels, from the left or about the middle. It answers
// where it ends.
func Small(img *image.RGBA, strokes []ink.Stroke, within ink.Box, r image.Rectangle, most float64, middled bool) (right int) {
	b := ink.Covered(strokes).Shared(within)
	if b.Empty() || r.Empty() {
		return r.Min.X
	}
	wide, tall := b.X1-b.X0, b.Y1-b.Y0
	by := min(most, float64(r.Dx())/wide, float64(r.Dy())/tall)
	left, top := float64(r.Min.X), float64(r.Min.Y)+(float64(r.Dy())-tall*by)/2
	if middled {
		left += (float64(r.Dx()) - wide*by) / 2
	}
	in := img.SubImage(r).(*image.RGBA)
	for _, st := range strokes {
		Ink(in, st, func(p ink.Point) ink.Point {
			return ink.Point{X: left + (p.X-b.X0)*by, Y: top + (p.Y-b.Y0)*by, W: p.W * by}
		})
	}
	return int(left) + int(wide*by)
}
