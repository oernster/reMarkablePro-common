package atlas

import (
	"image"
	"testing"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
)

// A tap opens a country that has something to show, on it or a finger's width off; nothing opens
// at sea, on a country with nothing or on the one the map is of.
func TestATapOnAMap(t *testing.T) {
	t.Parallel()
	const degree = geography.UnitsPerDegree
	square := func(west int) geography.Ring {
		w := west * degree
		return geography.NewRing([]geography.Point{{X: int16(w), Y: 0}, {X: int16(w + degree), Y: 0}, {X: int16(w + degree), Y: degree}, {X: int16(w), Y: degree}})
	}
	rings := geography.Rings{square(0), square(3), square(6)}
	var lands []countries.Land
	for i, code := range []string{"AA", "BB", "CC"} {
		lands = append(lands, countries.Land{Code: code, Land: rings.Land([]int{i})})
	}
	field := geography.Extent{West: 0, South: -1, East: 10, North: 2, Squeeze: 1}
	m := MapChart{Frame: field.On(field.Whole(), 1000, 300), Outlines: countries.NewOutlines(rings, lands), Counts: map[string]int{"AA": 2, "CC": 1}, Here: "CC"}
	for _, c := range []struct {
		what string
		x, y int
		want string
	}{{"a country", 50, 150, "AA"}, {"the sea beside it", 115, 150, "AA"}, {"the open sea", 200, 150, ""}, {"a country with nothing", 350, 150, ""}, {"the one shown", 650, 150, ""}} {
		if got := m.Tapped(image.Pt(c.x, c.y)); got != c.want {
			t.Errorf("a tap on %s opens %q", c.what, got)
		}
	}
}
