package screens

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// IconSize is the side of an app's AppLoad launcher icon, matching the icons
// AppLoad's own apps ship (512 by 512, measured on the tablet).
const IconSize = 512

// MenuMargin widens the menu control's tap target beyond its drawing, since a
// finger is wider than the bars.
const MenuMargin = 24

// MenuHit reports whether a tap at p is on the menu control drawn in r.
func MenuHit(r image.Rectangle, p image.Point) bool { return p.In(r.Inset(-MenuMargin)) }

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
