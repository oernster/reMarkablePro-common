package screens

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// The menu control's drawing: three bars, centred in its rectangle.
const (
	menuBars    = 3
	menuBarW    = 64
	menuBarH    = 8
	menuBarStep = 20
)

// MenuControl draws the corner control that opens the menu in r.
func MenuControl(c canvas.Canvas, r image.Rectangle) {
	left := r.Min.X + (r.Dx()-menuBarW)/2
	top := r.Min.Y + (r.Dy()-((menuBars-1)*menuBarStep+menuBarH))/2
	for i := range menuBars {
		y := top + i*menuBarStep
		c.Fill(image.Rect(left, y, left+menuBarW, y+menuBarH), theme.Black)
	}
}
