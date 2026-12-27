// Package theme is the home of the colours the shared screens draw with. An
// app's own theme takes these from here and adds its own, so each value is
// written once.
package theme

import "image/color"

var (
	Black = color.RGBA{0x00, 0x00, 0x00, 0xff}
	White = color.RGBA{0xff, 0xff, 0xff, 0xff}
	Red   = color.RGBA{0xff, 0x00, 0x00, 0xff}
)

// The other pure hues, which with Red are the ones a colour probe showed
// vivid and distinct on the panel; darker or muted shades read as grey on it.
var (
	Orange = color.RGBA{0xff, 0x80, 0x00, 0xff}
	Yellow = color.RGBA{0xff, 0xff, 0x00, 0xff}
	Green  = color.RGBA{0x00, 0xff, 0x00, 0xff}
	Cyan   = color.RGBA{0x00, 0xff, 0xff, 0xff}
	Blue   = color.RGBA{0x00, 0x00, 0xff, 0xff}
	Purple = color.RGBA{0x80, 0x00, 0xff, 0xff}

	// Magenta completes the hues a pen may write in; it is yet to be judged on
	// the panel.
	Magenta = color.RGBA{0xff, 0x00, 0xff, 0xff}
)

// Grey is ink half way to white.
var Grey = color.RGBA{0x80, 0x80, 0x80, 0xff}

// Idle is a button that does nothing now.
var Idle = color.RGBA{0xaa, 0xaa, 0xaa, 0xff}

// Stale marks something out of date, such as a story shown from its summary
// while its full text is read.
var Stale = Red

// Note says what came of something asked for; Line is a thin line between things.
var (
	Note = Red
	Line = Idle
)

// Own is the reader's own point on a chart; Other one that stands beside it.
var (
	Own   = Red
	Other = Yellow
)

// Edge is the colour of a line round a box of colour c, which shows against it.
func Edge(c color.RGBA) color.RGBA {
	if c == Black {
		return Line
	}
	return Black
}
