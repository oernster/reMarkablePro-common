package atlas

import (
	"image"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
)

// MapChart is a map of the countries ready to be drawn: Counts are how many things each has by
// its code, Here the code of the one it is of; empty for a map of all.
type MapChart struct {
	geography.Frame
	*countries.Outlines
	Counts map[string]int
	Here   string
}

// MapPart is a part of a map with a line round it: its corners and what is written over it.
type MapPart struct {
	NorthWest, SouthEast geography.Place
	Label                string
}

// tapReach is how far off a small country a tap may be to open it, in pixels.
const tapReach = 24

// Tapped is the code of the country that a tap at a pixel of the map opens: one that has
// something to show, save the one whose own map it is. It is empty where there is none.
func (m MapChart) Tapped(at image.Point) string {
	opens := func(code string) bool { return m.Counts[code] > 0 && code != m.Here }
	p, off := m.Place(float64(at.X), float64(at.Y)), m.Place(float64(at.X+tapReach), float64(at.Y))
	if l := m.At(p, off.Lon-p.Lon, opens); l != nil && opens(l.Code) {
		return l.Code
	}
	return ""
}
