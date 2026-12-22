package screens

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// ButtonEdge is the width of a button's edge on an app's own screens.
const ButtonEdge = 4

// LabelDrop is how far under a button's middle the baseline of a label of a
// size sits.
func LabelDrop(px int) int {
	const drop = 0.36 // of the size
	return int(drop * float64(px))
}

// Boxed draws a square-cornered white box.
func Boxed(c canvas.Canvas, r image.Rectangle, width float64) {
	c.Panel(r, 0, width, theme.White, theme.Black)
}

// Button draws a button with its label in the middle.
func Button(c canvas.Canvas, r image.Rectangle, label string, px int) {
	Boxed(c, r, ButtonEdge)
	c.Text(label, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+LabelDrop(px), px, true, theme.Black, canvas.Middle)
}

// ButtonOn draws a button that is on: white on black.
func ButtonOn(c canvas.Canvas, r image.Rectangle, label string, px int) {
	c.Fill(r, theme.Black)
	c.Text(label, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+LabelDrop(px), px, true, theme.White, canvas.Middle)
}
