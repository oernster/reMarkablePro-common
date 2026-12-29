package screens

import (
	"context"
	"image"
	"image/color"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// A toggle screen is a choice screen whose choices are each on or off: a box
// on each button, filled with a tick when on and empty when off, then Back,
// then a note beneath, if any. Its buttons sit where a choice screen's do.

// Toggle box drawing.
const (
	toggleBox      = 64
	toggleBoxEdge  = 6
	toggleTickEdge = 10
	// NoteDrop is the note's baseline below Back; NotePx its size, the
	// reading size of every app.
	NoteDrop = 110
	NotePx   = 52
)

// tickShape is the tick's three points as shares of its box, left to right.
var tickShape = [][2]float64{{0.2, 0.52}, {0.42, 0.74}, {0.8, 0.28}}

// Toggler draws a toggle screen in one layout: Shared is where its buttons
// sit.
type Toggler interface {
	Shared() Geometry
	Toggles(title string, labels []string, on []bool, note string) *image.RGBA
}

// Toggles draws a toggle screen: the title, a button per label with its box
// (on[i] fills it), Back, then note in red beneath. A label too long for its
// button is cut with an ellipsis.
func (p *Painter) Toggles(title string, labels []string, on []bool, note string) *image.RGBA {
	c := p.frame()
	c.Text(title, p.g.Width/2, ChoiceTitleY, ChoiceTitlePx, true, theme.Black, canvas.Middle)
	buttons := p.g.ChoiceButtons(len(labels))
	px := ChoicePxFor(len(labels))
	back := buttons[len(buttons)-1]
	for i, b := range buttons[:len(buttons)-1] {
		c.Panel(b, Radius, choiceEdgeWidth, nil, theme.Black)
		box := Rect(b.Min.X+Pad, b.Min.Y+(b.Dy()-toggleBox)/2, toggleBox, toggleBox)
		toggleMark(c, box, i < len(on) && on[i])
		space := ToggleLabelSpace(b)
		label := text.FitWords(labels[i], c.Fits(space.Dx(), px, true))
		c.Text(label, space.Min.X+space.Dx()/2, b.Min.Y+b.Dy()/2+choiceTextDrop, px, true, theme.Black, canvas.Middle)
	}
	c.Panel(back, Radius, choiceEdgeWidth, nil, theme.Black)
	c.Text(BackLabel, back.Min.X+back.Dx()/2, back.Min.Y+back.Dy()/2+choiceTextDrop, px, true, theme.Black, canvas.Middle)
	if note != "" {
		c.Text(note, p.g.Width/2, back.Max.Y+NoteDrop, NotePx, true, theme.Red, canvas.Middle)
	}
	return c.Img
}

// ToggleLabelSpace is where a toggle button b's label sits: right of its box,
// inside the button's padding.
func ToggleLabelSpace(b image.Rectangle) image.Rectangle {
	return image.Rect(b.Min.X+Pad+toggleBox+Pad, b.Min.Y, b.Max.X-Pad, b.Max.Y)
}

// toggleMark draws the box in r: filled black with a white tick when on,
// else an empty outline.
func toggleMark(c canvas.Canvas, r image.Rectangle, on bool) {
	if !on {
		c.Panel(r, 0, toggleBoxEdge, nil, theme.Black)
		return
	}
	c.Fill(r, theme.Black)
	pts := make([][2]float64, len(tickShape))
	for i, s := range tickShape {
		pts[i] = [2]float64{float64(r.Min.X) + s[0]*float64(r.Dx()), float64(r.Min.Y) + s[1]*float64(r.Dy())}
	}
	c.Polyline(pts, toggleTickEdge, func(int) color.Color { return theme.White })
}

// Toggle shows a toggle screen and answers the index of the choice tapped,
// else Back, Timeout or Gone. A tap on no button is ignored.
func (s Session) Toggle(ctx context.Context, t func() Toggler, title string, labels []string, on []bool, note string) int {
	i := s.buttons(ctx, func() *image.RGBA { return t().Toggles(title, labels, on, note) },
		func() []image.Rectangle { return t().Shared().ChoiceButtons(len(labels)) })
	if i == Shown(len(labels)) {
		return Back
	}
	return i
}
