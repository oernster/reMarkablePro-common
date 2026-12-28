package atlas

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
)

// made is a collection of six things over three countries in a row, the first two of which are on
// the nearer map: nothing was made in the third.
func made() MadeOn {
	const degree = geography.UnitsPerDegree
	square := func(west int) geography.Ring {
		w := west * degree
		return geography.NewRing([]geography.Point{{X: int16(w), Y: 0}, {X: int16(w + degree), Y: 0}, {X: int16(w + degree), Y: degree}, {X: int16(w), Y: degree}})
	}
	rings := geography.Rings{square(0), square(3), square(6), square(9)}
	var lands []countries.Land
	for i, name := range []string{"Aland", "Bland", "Cland", "Dland"} {
		lands = append(lands, countries.Land{Code: name[:1], Names: []string{name, name + " again"}, Land: rings.Land([]int{i})})
	}
	return MadeOn{
		Outlines: countries.NewOutlines(rings, lands),
		World:    geography.Extent{West: 0, South: -1, East: 10, North: 2, Squeeze: 1},
		Near:     geography.Extent{West: 0, South: -1, East: 5, North: 2, Squeeze: 1},
		Words:    "%d of %d.",
		Things: []MadeThing{
			{Name: "one", Date: "1900", Country: "B"}, {Name: "two", Date: "1901", Country: "A"}, {Name: "three", Date: "1902", Record: "A or B"},
			{Name: "four", Date: "1903", Country: "B", Notice: "Replica"}, {Name: "five", Date: "1904", Notice: "Model"}, {Name: "six", Date: "1905", Country: "D"},
		},
	}
}

var rooms = MadeRooms{World: image.Pt(1000, 300), Near: image.Pt(500, 300)}

// The countries come with the most first, those with as many by name; each has its number on
// one map and its count on both.
func TestTheCountriesThingsWereMadeIn(t *testing.T) {
	t.Parallel()
	m := made()
	page := m.Page(MadeAt{Last: 3}, rooms)
	if want := []MadeRow{{At: 0, Name: "Bland", Count: "2"}, {At: 1, Name: "Aland", Count: "1"}, {At: 2, Name: "Dland", Count: "1"}}; !slices.Equal(page.Rows, want) {
		t.Errorf("listed are %v", page.Rows)
	}
	if page.Title != "Countries: 3" || page.Words != "4 of 6." || !page.Countries || page.OffMap || page.First != 0 {
		t.Errorf("the page says %+v", page)
	}
	if w, n := page.World.Numbered.Counts, page.Near.Numbered.Counts; len(w) != 1 || w["D"] != 1 || len(n) != 2 || n["B"] != 2 {
		t.Errorf("numbered are %v on the world and %v on the nearer map", w, n)
	}
	if len(page.World.Chart.Counts) != 3 || len(page.Near.Chart.Counts) != 3 {
		t.Error("a map does not know every country")
	}
	near := MapPart{NorthWest: geography.Place{Lat: 2}, SouthEast: geography.Place{Lon: 5, Lat: -1}}
	if page.Part != near {
		t.Errorf("the nearer map is at %v", page.Part)
	}
}

// Beside the maps stand the things of one country or those of none, what is no original saying
// so first; the page opens at the one last looked at.
func TestTheThingsBesideTheMaps(t *testing.T) {
	t.Parallel()
	m := made()
	page := m.Page(MadeAt{Land: "B", Last: 3}, rooms)
	if want := []MadeRow{{At: 0, Name: "one", Under: "1900"}, {At: 3, Name: "four", Under: "Replica. 1903"}}; !slices.Equal(page.Rows, want) {
		t.Errorf("of a country are %v", page.Rows)
	}
	if page.Title != "Bland: 2" || page.First != 1 || page.Note != "" || page.World.Chart.Here != "B" {
		t.Errorf("its page says %+v", page)
	}
	page = m.Page(MadeAt{OffMap: true}, rooms)
	if want := []MadeRow{{At: 2, Name: "three", Under: "Its record: A or B"}, {At: 4, Name: "five", Under: "Model. 1904"}}; !slices.Equal(page.Rows, want) {
		t.Errorf("of none are %v", page.Rows)
	}
	if page.Title != "Not on the map: 2" || page.First != 0 || page.Note == "" || !page.OffMap {
		t.Errorf("their page says %+v", page)
	}
}

func TestWhatNothingWasMadeInIsNone(t *testing.T) {
	t.Parallel()
	m := made()
	for at, want := range map[MadeAt]MadeAt{
		{Land: "C", OffMap: true}: {OffMap: true}, {Land: "B", OffMap: true}: {Land: "B"}, {Land: "nowhere"}: {}, {}: {},
	} {
		if got := m.Mended(at); got != want {
			t.Errorf("%+v is mended to %+v", at, got)
		}
	}
	if m.In("") != "no country recorded" || m.In("A") != "made in Aland" {
		t.Errorf("they are called %q and %q", m.In(""), m.In("A"))
	}
}

func TestACountryIsFound(t *testing.T) {
	t.Parallel()
	found := MadeFound(made(), func(code string) string { return "page of " + code })
	if len(found) != 3 {
		t.Fatalf("%d are found", len(found))
	}
	first, last := found[0], found[2]
	if first.Name != "Bland" || first.Under != "Collection: 2 objects made there" || !slices.Equal(first.Also, []string{"Bland", "Bland again"}) || first.Page != "page of B" {
		t.Errorf("first is %+v", first)
	}
	if last.Under != "Collection: 1 object made there" {
		t.Errorf("last is %+v", last)
	}
}
