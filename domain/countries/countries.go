// Package countries is the countries of the world as they lie on a map: which is at a place, which
// lies near one and where the main part of one is.
package countries

import "remarkablepro-common/domain/geography"

// Told says in an app's sources what the map is and how it differs from its source.
const Told = "The outlines are Natural Earth 5.1.2 at 1:50 million, in the public domain. They show who holds a border and not who claims it, except that Crimea is drawn as part of Ukraine. Antarctica is left out."

// Land is a country as it lies on the map. Code is empty for one with no letters of its own.
type Land struct {
	Code  string
	Names []string // what the source of the outlines calls it
	geography.Land
}

// Outlines are the lands of the map.
type Outlines struct {
	Rings geography.Rings
	Lands []Land
	at    map[string]int
}

// NewOutlines is the map of lands made of rings. Where several have one code the first of
// them stands for it.
func NewOutlines(rings geography.Rings, lands []Land) *Outlines {
	o := &Outlines{Rings: rings, Lands: lands, at: map[string]int{}}
	for i, l := range lands {
		if _, known := o.at[l.Code]; !known && l.Code != "" {
			o.at[l.Code] = i
		}
	}
	return o
}

// Land is that of a country's code; nil for none.
func (o *Outlines) Land(code string) *Land {
	if i, ok := o.at[code]; ok {
		return &o.Lands[i]
	}
	return nil
}

// around is the box that reaches reach degrees from p on every side.
func around(p geography.Place, reach float64) geography.Box {
	x, y := p.Units()
	reach *= geography.UnitsPerDegree
	return geography.Box{West: x - reach, South: y - reach, East: x + reach, North: y + reach}
}

// Near reports whether any of l lies within reach degrees of p.
func (o *Outlines) Near(l *Land, p geography.Place, reach float64) bool {
	return o.Rings.Meets(l.Land, around(p, reach))
}

// steps are how many times At looks further out, so that it finds the nearest.
const steps = 4

// At is the land that holds p; at sea the nearest within reach degrees that wanted answers yes
// to, since a finger is wider than a small island. It is nil where there is none.
func (o *Outlines) At(p geography.Place, reach float64, wanted func(code string) bool) *Land {
	x, y := p.Units()
	for i := range o.Lands {
		if o.Rings.Holds(o.Lands[i].Land, x, y) {
			return &o.Lands[i]
		}
	}
	for step := range steps {
		for i := range o.Lands {
			if l := &o.Lands[i]; wanted(l.Code) && o.Near(l, p, reach*float64(step+1)/steps) {
				return l
			}
		}
	}
	return nil
}

// apart is how far a piece of a country may lie from the rest of it, as a share of how far
// that reaches, to be shown with it.
const apart = 0.05

// Main is the box round the largest piece of l with what lies close to it: the country
// without its lands across the sea.
func (o *Outlines) Main(l *Land) geography.Box {
	var main geography.Box
	for _, n := range l.Rings {
		if b := o.Rings[n].Box; size(b) > size(main) {
			main = b
		}
	}
	for grew := true; grew; {
		grew = false
		for _, n := range l.Rings {
			b := o.Rings[n].Box
			reach := apart * max(main.East-main.West, main.North-main.South)
			near := geography.Box{West: main.West - reach, South: main.South - reach, East: main.East + reach, North: main.North + reach}
			if near.Meets(b) && !main.Holds(b) {
				main, grew = main.Join(b), true
			}
		}
	}
	return main
}

func size(b geography.Box) float64 { return (b.East - b.West) * (b.North - b.South) }
