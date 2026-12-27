package theme

import "image/color"

// Tint is a step of how many things a country on a map has, from Least up to the next step. Words
// say so in the map's key.
type Tint struct {
	Least int
	Col   color.RGBA
	Words string
}

// Tints are the steps, the least first; the last, whose Least is 0, is of a country with nothing.
type Tints []Tint

// Counted is the colour of a country with n things.
func (of Tints) Counted(n int) color.RGBA {
	col := White
	for _, t := range of {
		if t.Least > 0 && n >= t.Least {
			col = t.Col
		}
	}
	return col
}
