package theme

import (
	"image/color"
	"math"
)

// The WCAG 2 relative luminance of an sRGB colour: each channel is
// linearised, then weighted by how bright the eye finds it.
const (
	channelMax     = 255.0
	linearBelow    = 0.04045
	linearSlope    = 12.92
	gammaOffset    = 0.055
	gammaScale     = 1.055
	gammaPower     = 2.4
	redWeight      = 0.2126
	greenWeight    = 0.7152
	blueWeight     = 0.0722
	contrastOffset = 0.05
)

// On is the text colour that reads best on bg: black or white, whichever
// has the higher WCAG 2 contrast with it.
func On(bg color.RGBA) color.RGBA {
	if Contrast(Black, bg) >= Contrast(White, bg) {
		return Black
	}
	return White
}

// Contrast is the WCAG 2 contrast ratio of two colours, from 1 to 21.
func Contrast(a, b color.RGBA) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + contrastOffset) / (min(la, lb) + contrastOffset)
}

func luminance(c color.RGBA) float64 {
	return redWeight*linear(c.R) + greenWeight*linear(c.G) + blueWeight*linear(c.B)
}

func linear(v uint8) float64 {
	s := float64(v) / channelMax
	if s <= linearBelow {
		return s / linearSlope
	}
	return math.Pow((s+gammaOffset)/gammaScale, gammaPower)
}
