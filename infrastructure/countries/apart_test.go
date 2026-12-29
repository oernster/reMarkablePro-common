package countries

import (
	"testing"

	"remarkablepro-common/domain/geography"
)

// Every land with letters of its own is found in the map built in and lies where it should; a
// country keeps only what is left to it.
func TestTheLandsShownApart(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	shown := all.Apart()
	for _, c := range []struct {
		name string
		at   geography.Place
		code string
	}{
		{"Cayenne", geography.Place{Lon: -52.5, Lat: 4.5}, "GF"}, {"Basse-Terre", geography.Place{Lon: -61.7, Lat: 16.15}, "GP"},
		{"Fort-de-France", geography.Place{Lon: -61, Lat: 14.65}, "MQ"}, {"Saint-Denis", geography.Place{Lon: 55.5, Lat: -21.1}, "RE"},
		{"Mamoudzou", geography.Place{Lon: 45.15, Lat: -12.8}, "YT"}, {"Longyearbyen", geography.Place{Lon: 16, Lat: 78.4}, "SJ"},
		{"Jan Mayen", geography.Place{Lon: -8.4, Lat: 71}, "SJ"}, {"Kralendijk", geography.Place{Lon: -68.3, Lat: 12.2}, "BQ"},
		{"Paris", geography.Place{Lon: 2.3, Lat: 48.8}, "FR"}, {"Ajaccio", geography.Place{Lon: 9, Lat: 42}, "FR"},
		{"Tromso", geography.Place{Lon: 19.5, Lat: 69.3}, "NO"}, {"Utrecht", geography.Place{Lon: 5.1, Lat: 52.1}, "NL"},
		{"Flying Fish Cove", geography.Place{Lon: 105.65, Lat: -10.45}, "CX"},
		{"West Island", geography.Place{Lon: 96.83, Lat: -12.17}, "CC"}, {"Canberra", geography.Place{Lon: 149.1, Lat: -35.3}, "AU"},
		{"Hargeisa", geography.Place{Lon: 44.1, Lat: 9.6}, "SO"}, {"Kyrenia", geography.Place{Lon: 33.3, Lat: 35.3}, "CY"},
	} {
		// A small island is found from just off its shore.
		const reach = 0.3
		if l := shown.At(c.at, reach, func(code string) bool { return code == c.code }); l == nil || l.Code != c.code {
			t.Errorf("%s is in %v", c.name, l)
		}
	}
	// A land that is only counted with another does not lend its name to it.
	for code, name := range map[string]string{"CY": "Cyprus", "SO": "Somalia"} {
		if l := shown.Land(code); l == nil || l.Names[0] != name {
			t.Errorf("%s is called %v", code, l)
		}
	}
	europe := geography.Box{West: -10, South: 35, East: 32, North: 72}
	const u = geography.UnitsPerDegree
	for _, code := range []string{"FR", "NO", "NL"} {
		b := shown.Land(code).Box
		if !europe.Holds(geography.Box{West: b.West / u, South: b.South / u, East: b.East / u, North: b.North / u}) {
			t.Errorf("%s still reaches over %v", code, b)
		}
	}
}
