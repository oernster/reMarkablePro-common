package screens

import (
	"image"
	"image/color"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Lines draws s wrapped to width from the baseline y, no line below last; it
// answers the baseline the next line would take.
func Lines(c canvas.Canvas, s string, x, y, step, width, last, px int, st canvas.Style) int {
	if s == "" || y > last {
		return y
	}
	for _, l := range Wrapped(c, s, width, (last-y)/step+1, px, st) {
		c.StyledText(l, x, y, px, st, theme.Black, canvas.Start)
		y += step
	}
	return y
}

// Wrapped is s in lines no wider than width, most of them at most: the last
// ends in an ellipsis when there is more.
func Wrapped(c canvas.Canvas, s string, width, most, px int, st canvas.Style) []string {
	fits := c.StyledFits(width, px, st)
	return text.WrapWords(text.BreakWords(s, fits), fits, most)
}

// InkOf is the colour of a button's sign: grey when it leads nowhere.
func InkOf(leads bool) color.Color {
	if leads {
		return theme.Black
	}
	return theme.Idle
}

// Arrow draws an arrow's box, pointing left for -1 and right for 1; grey when
// it leads nowhere.
func Arrow(c canvas.Canvas, r image.Rectangle, points float64, leads bool) {
	// The arrow's reach from the middle of a box this tall.
	const tall, tip, back, half = 104.0, 30, 22, 36
	k := float64(r.Dy()) / tall
	c.Panel(r, 0, ButtonEdge, theme.White, InkOf(leads))
	x, y := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2)
	c.Polygon([][2]float64{{x + points*tip*k, y}, {x - points*back*k, y - half*k}, {x - points*back*k, y + half*k}}, InkOf(leads))
}

var house = [][2]float64{{-26, 2}, {0, -24}, {26, 2}, {26, 28}, {8, 28}, {8, 8}, {-8, 8}, {-8, 28}, {-26, 28}, {-26, 2}}

// HouseSign draws the way home about g's origin, filled when it is the page
// showing.
func HouseSign(g canvas.Canvas, stroke float64, filled bool) {
	if filled {
		g.Polygon(house, theme.Black)
	}
	Strokes(g, theme.Black, stroke, house)
}

// GlassSign draws the search's magnifying glass about g's origin.
func GlassSign(g canvas.Canvas, stroke float64) {
	const at, glass = -5, 23
	g.Ring(at, at, glass, stroke, theme.Black)
	Strokes(g, theme.Black, stroke, [][2]float64{{10, 10}, {28, 28}})
}
