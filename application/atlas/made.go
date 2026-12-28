package atlas

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
)

// MadeThing is a thing of a collection as the page of where they were made has it. Country is the
// code of the one its record names; empty for none. Record is what that says of the place where
// it names no single country. Notice is the word for what is no original; empty for one.
type MadeThing struct{ Name, Date, Notice, Country, Record string }

// MadeOn is a collection on two maps, the world and the Near part of it drawn larger, where many of
// the countries are small. Words say what the numbers count, with how many of the things are on
// the maps and how many there are.
type MadeOn struct {
	*countries.Outlines
	Things      []MadeThing
	World, Near geography.Extent
	Words       string
}

// MadeAt is where the reader is on the page: beside the maps is what was made in Land, a
// country's code, else what is OffMap, else the countries. Last is the place among all of the
// thing last looked at.
type MadeAt struct {
	Land   string
	OffMap bool
	Last   int
}

// MadeRooms are the sizes of the two maps on a page.
type MadeRooms struct{ World, Near image.Point }

// MadeMap is one of the maps. Numbered is the same with the counts of those countries alone
// whose numbers stand on it, since a country has its number once.
type MadeMap struct{ Chart, Numbered MapChart }

// MadeRow is a line of the list beside the maps: At is the place of a country among those of
// the list or that of a thing among all of them.
type MadeRow struct {
	At                 int
	Name, Under, Count string
}

// MadePage is the page of where the things were made. Part is that of the nearer map on the world.
type MadePage struct {
	World, Near MadeMap
	Part        MapPart
	// Words say what the numbers count; Note what is in the list, empty where its title does.
	Words, Title, Note string
	Rows               []MadeRow
	// First is the row of the thing last looked at.
	First int
	// Countries says that the rows are of them; OffMap that they are of what is on no map.
	Countries, OffMap bool
}

// MadeLand is a country with how many of the things were made there.
type MadeLand struct {
	Code, Name string
	Count      int
}

// MadeFound are the countries as a search has them; page is an app's own of the things of one.
func MadeFound[P any](m MadeOn, page func(code string) P) (all []Findable[P]) {
	for _, l := range m.Lands() {
		all = append(all, Findable[P]{
			Name: l.Name, Under: "Collection: " + HowMany(l.Count, "object") + " made there", Also: m.Land(l.Code).Names, Page: page(l.Code),
		})
	}
	return all
}

// NoCountry says of a list that it is of what is on no map.
const NoCountry = "no country recorded"

func (m MadeOn) counts() map[string]int {
	counts := map[string]int{}
	for _, t := range m.Things {
		if t.Country != "" {
			counts[t.Country]++
		}
	}
	return counts
}

// Lands are the countries the things were made in, those with the most first.
func (m MadeOn) Lands() (all []MadeLand) {
	for code, n := range m.counts() {
		all = append(all, MadeLand{code, m.Name(code), n})
	}
	slices.SortFunc(all, func(a, b MadeLand) int { return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Name, b.Name)) })
	return all
}

// Name is what the source of the outlines calls a country.
func (m MadeOn) Name(code string) string { return m.Land(code).Names[0] }

// In says which things were made in a country; for none those on no map.
func (m MadeOn) In(land string) string {
	if land == "" {
		return NoCountry
	}
	return "made in " + m.Name(land)
}

// Mended is at with a country that nothing here was made in taken for none.
func (m MadeOn) Mended(at MadeAt) MadeAt {
	if m.counts()[at.Land] == 0 {
		at.Land = ""
	}
	at.OffMap = at.OffMap && at.Land == ""
	return at
}

// OnMaps is how many of the things are on the maps.
func (m MadeOn) OnMaps() (n int) {
	for _, many := range m.counts() {
		n += many
	}
	return n
}

// Page is that page.
func (m MadeOn) Page(at MadeAt, rooms MadeRooms) MadePage {
	counts := m.counts()
	small, large := map[string]int{}, map[string]int{}
	for code, n := range counts {
		if m.Near.Has(m.Main(m.Land(code)).Middle()) {
			large[code] = n
		} else {
			small[code] = n
		}
	}
	drawn := func(e geography.Extent, room image.Point, own map[string]int) MadeMap {
		chart := MapChart{Frame: e.On(e.Whole(), room.X, room.Y), Outlines: m.Outlines, Counts: counts, Here: at.Land}
		numbered := chart
		numbered.Counts = own
		return MadeMap{chart, numbered}
	}
	page := MadePage{
		World: drawn(m.World, rooms.World, small), Near: drawn(m.Near, rooms.Near, large),
		Words: fmt.Sprintf(m.Words, m.OnMaps(), len(m.Things)),
	}
	page.Part = MapPart{NorthWest: page.Near.Chart.Place(0, 0), SouthEast: page.Near.Chart.Place(float64(rooms.Near.X), float64(rooms.Near.Y))}
	switch {
	case at.Land != "":
		page.Rows, page.Title = m.rows(at), m.Name(at.Land)
	case at.OffMap:
		page.OffMap, page.Title, page.Note = true, "Not on the map", "No single country of making is recorded here for these."
		page.Rows = m.rows(at)
	default:
		page.Countries, page.Title = true, "Countries"
		for i, l := range m.Lands() {
			page.Rows = append(page.Rows, MadeRow{At: i, Name: l.Name, Count: Count(l.Count)})
		}
	}
	if !page.Countries {
		page.First = max(0, slices.IndexFunc(page.Rows, func(r MadeRow) bool { return r.At == at.Last }))
	}
	page.Title += ": " + Count(len(page.Rows))
	return page
}

// rows are the things of a country, else those of no known one where none is given, each
// under its date or what its record says of the place; what is no original says so first.
func (m MadeOn) rows(at MadeAt) (rows []MadeRow) {
	for i, t := range m.Things {
		if t.Country != at.Land {
			continue
		}
		line := t.Date
		if at.OffMap && t.Record != "" {
			line = "Its record: " + t.Record
		}
		if t.Notice != "" {
			line = t.Notice + ". " + line
		}
		rows = append(rows, MadeRow{At: i, Name: t.Name, Under: line})
	}
	return rows
}
