package countries

import (
	"slices"

	"remarkablepro-common/domain/geography"
)

// governed is a land with two letters of its own that the outlines join to the country that
// governs it: where it lies, in degrees.
type governed struct {
	by, code, name string
	in             []geography.Box
}

// joined are all of them. Bonaire has Saba and Saint Eustatius with it, as its letters have;
// Svalbard has Jan Mayen.
var joined = []governed{
	{"FR", "GF", "French Guiana", []geography.Box{{West: -56, South: 1, East: -50, North: 7}}},
	{"FR", "GP", "Guadeloupe", []geography.Box{{West: -62, South: 15.7, East: -60.9, North: 16.6}}},
	{"FR", "MQ", "Martinique", []geography.Box{{West: -61.4, South: 14.2, East: -60.7, North: 15}}},
	{"FR", "RE", "Reunion", []geography.Box{{West: 55, South: -21.6, East: 56, North: -20.6}}},
	{"FR", "YT", "Mayotte", []geography.Box{{West: 44.8, South: -13.2, East: 45.5, North: -12.4}}},
	{"NO", "SJ", "Svalbard and Jan Mayen", []geography.Box{{West: 10, South: 74, East: 36, North: 81.5}, {West: -10, South: 70.5, East: -7, North: 71.5}}},
	{"AU", "CX", "Christmas Island", []geography.Box{{West: 105, South: -11, East: 106, North: -10}}},
	{"AU", "CC", "Cocos Islands", []geography.Box{{West: 96, South: -13, East: 97.5, North: -11}}},
	{"NL", "BQ", "Bonaire", []geography.Box{{West: -69, South: 11.5, East: -62, North: 18}}},
}

// counted are the lands with no letters of their own, by a name of the outlines', whose figures
// are given under those of another country.
var counted = map[string]string{"Somaliland": "SO", "N. Cyprus": "CY"}

func (g governed) holds(b geography.Box) bool {
	return slices.ContainsFunc(g.in, func(in geography.Box) bool {
		const u = geography.UnitsPerDegree
		return geography.Box{West: in.West * u, South: in.South * u, East: in.East * u, North: in.North * u}.Holds(b)
	})
}

// Apart is the map with each land under the two letters its figures are counted by, for an app
// that shades countries by theirs: one with letters of its own apart from the country that
// governs it, one with none under those of the country it is counted with.
func (o *Outlines) Apart() *Outlines {
	lands := slices.Clone(o.Lands)
	for _, g := range joined {
		for i, l := range lands {
			if l.Code != g.by {
				continue
			}
			var own, rest []int
			for _, n := range l.Rings {
				if g.holds(o.Rings[n].Box) {
					own = append(own, n)
				} else {
					rest = append(rest, n)
				}
			}
			if len(own) == 0 {
				continue
			}
			// A land all of which has its own letters is left with none of the map.
			lands[i].Land = o.Rings.Land(rest)
			lands = append(lands, Land{Code: g.code, Names: []string{g.name}, Land: o.Rings.Land(own)})
		}
	}
	with := map[int]bool{} // those counted with another
	for i, l := range lands {
		for _, name := range l.Names {
			if code, known := counted[name]; known && l.Code == "" {
				lands[i].Code, with[i] = code, true
			}
		}
	}
	shown := NewOutlines(o.Rings, lands)
	// The letters name the country they belong to, wherever the map has it.
	for i, l := range lands {
		if first, has := shown.at[l.Code]; has && with[first] && !with[i] {
			shown.at[l.Code] = i
		}
	}
	return shown
}
