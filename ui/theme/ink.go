package theme

import (
	"image/color"

	"remarkablepro-common/domain/ink"
)

var inks = [ink.Hues]color.RGBA{
	ink.Black: Black, ink.Grey: Grey, ink.White: White, ink.Blue: Blue, ink.Red: Red,
	ink.Green: Green, ink.Yellow: Yellow, ink.Cyan: Cyan, ink.Magenta: Magenta, ink.Orange: Orange,
}

// Ink is the colour a pen writes in.
func Ink(h ink.Hue) color.RGBA { return inks[h] }
