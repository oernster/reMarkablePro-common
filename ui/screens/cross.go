package screens

import (
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Cross draws a cross about x, y, its arms reaching reach along each side.
func Cross(c canvas.Canvas, x, y, reach float64) {
	const stroke = 9
	Strokes(c, theme.Black, stroke, [][2]float64{{x - reach, y - reach}, {x + reach, y + reach}}, [][2]float64{{x + reach, y - reach}, {x - reach, y + reach}})
}
