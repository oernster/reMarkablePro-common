package theme

import "image/color"

// named are the hues by how a drawing kept as data names them.
var named = map[string]color.RGBA{
	"000000": Black, "ff0000": Red, "ff8000": Orange, "ffff00": Yellow, "00ff00": Green, "00ffff": Cyan, "0000ff": Blue, "8000ff": Purple,
}

// Named is the pure hue of a name such as "ff8000"; white for any other.
func Named(name string) color.RGBA {
	if c, ok := named[name]; ok {
		return c
	}
	return White
}
