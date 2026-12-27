package theme

import (
	"encoding/hex"
	"image/color"
)

// named are the hues by how a drawing kept as data names them.
var named = map[string]color.RGBA{
	"000000": Black, "ff0000": Red, "ff8000": Orange, "ffff00": Yellow, "00ff00": Green, "00ffff": Cyan, "0000ff": Blue, "8000ff": Purple,
}

// Named is the pure hue of a name such as "ff8000" or the grey of one such as "606060"; white
// for any other, since a muted shade reads as some grey of the panel's own choosing.
func Named(name string) color.RGBA {
	if c, ok := named[name]; ok {
		return c
	}
	if of, err := hex.DecodeString(name); err == nil && len(of) == 3 && of[0] == of[1] && of[1] == of[2] {
		return color.RGBA{R: of[0], G: of[1], B: of[2], A: White.A}
	}
	return White
}
