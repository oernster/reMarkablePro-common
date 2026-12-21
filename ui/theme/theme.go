// Package theme is the home of the colours the shared screens draw with. An
// app's own theme takes these from here and adds its own, so each value is
// written once.
package theme

import "image/color"

var (
	Black = color.RGBA{0x00, 0x00, 0x00, 0xff}
	White = color.RGBA{0xff, 0xff, 0xff, 0xff}
	Red   = color.RGBA{0xd6, 0x2a, 0x1f, 0xff}
)

// Stale marks something out of date, such as a story shown from its summary
// while its full text is read.
var Stale = Red
