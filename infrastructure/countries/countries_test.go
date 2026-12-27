package countries

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/rings"
)

// drawn is a source of the outlines in the form of Natural Earth's.
func drawn(lands ...string) rings.File {
	body := []byte(`{"type":"FeatureCollection","features":[` + strings.Join(lands, ",") + `]}`)
	sum := sha256.Sum256(body)
	return rings.File{Name: "drawn.geojson", Sum: hex.EncodeToString(sum[:]), Body: body}
}

// square is one of them: a square of a degree.
func square(code, name, long string, west int) string {
	return fmt.Sprintf(`{"type":"Feature","properties":{"ISO_A2_EH":%q,"NAME":%q,"NAME_LONG":%q,"NAME_EN":%q},"geometry":{"type":"Polygon","coordinates":[[[%[5]d,0],[%[6]d,0],[%[6]d,1],[%[5]d,1],[%[5]d,0]]]}}`,
		code, name, long, long, west, west+1)
}

// A map made from its source reads back with each land's code, names and shape; one
// with no code is told apart and Antarctica is left out.
func TestTheOutlinesReadBack(t *testing.T) {
	t.Parallel()
	raw, told, err := Make(drawn(square("AA", "Aland", "The Land of A", 10), square("-99", "Bland", "Bland", 11), square("AQ", "Antarctica", "", 20)))
	if err != nil || !strings.HasPrefix(told, "2 lands of 2 rings") {
		t.Fatal(told, err)
	}
	all, err := Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, b := all.Lands[0], all.Lands[1]
	if a.Code != "AA" || !slices.Equal(a.Names, []string{"Aland", "The Land of A"}) || b.Code != "" || !slices.Equal(b.Names, []string{"Bland"}) {
		t.Errorf("the lands are %v and %v", a, b)
	}
	const unit = geography.UnitsPerDegree
	if want := (geography.Box{West: 10 * unit, South: 0, East: 11 * unit, North: unit}); a.Box != want {
		t.Errorf("a land lies in %v, not %v", a.Box, want)
	}
}

// A source that has changed, one with no shape and a damaged file are refused.
func TestBadOutlinesAreRefused(t *testing.T) {
	t.Parallel()
	good := drawn(square("AA", "Aland", "", 10))
	changed, line := good, `{"type":"Feature","properties":{"NAME":"Line"},"geometry":{"type":"Point","coordinates":[1,2]}}`
	changed.Body = append([]byte(" "), changed.Body...)
	for name, f := range map[string]rings.File{"changed": changed, "no shape": drawn(line)} {
		if _, _, err := Make(f); err == nil {
			t.Errorf("a source that is %s is read", name)
		}
	}
	raw, _, err := Make(good)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"empty": nil, "cut short": raw[:len(raw)-8], "of another format": append([]byte("X"), raw...)} {
		if _, err := Read(body); !errors.Is(err, ErrData) {
			t.Errorf("a file that is %s is answered with %v", name, err)
		}
	}
}

// Crimea is part of Ukraine on the map built in; the rest of Russia stays where it was.
func TestCrimeaIsPartOfUkraine(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		at   geography.Place
		code string
	}{
		{"Simferopol", geography.Place{Lon: 34.1, Lat: 44.95}, "UA"}, {"Sevastopol", geography.Place{Lon: 33.6, Lat: 44.58}, "UA"}, {"Kerch", geography.Place{Lon: 36.4, Lat: 45.35}, "UA"},
		{"Kyiv", geography.Place{Lon: 30.5, Lat: 50.4}, "UA"}, {"Krasnodar", geography.Place{Lon: 39, Lat: 45}, "RU"}, {"Moscow", geography.Place{Lon: 37.6, Lat: 55.7}, "RU"},
	} {
		if l := all.At(c.at, 0, func(string) bool { return false }); l == nil || l.Code != c.code {
			t.Errorf("%s is in %v", c.name, l)
		}
	}
}

// Crimea goes to Ukraine as the map is made; the other pieces of Russia stay.
func TestCrimeaIsMoved(t *testing.T) {
	t.Parallel()
	russia := `{"type":"Feature","properties":{"ISO_A2_EH":"RU","NAME":"Russia"},"geometry":{"type":"MultiPolygon","coordinates":[[[[60,60],[61,60],[61,61],[60,60]]],[[[33,45],[34,45],[34,46],[33,45]]]]}}`
	raw, _, err := Make(drawn(russia, square("UA", "Ukraine", "", 30)))
	if err != nil {
		t.Fatal(err)
	}
	all, err := Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	if r, u := all.Land("RU"), all.Land("UA"); !slices.Equal(r.Rings, []int{0}) || !slices.Equal(u.Rings, []int{2, 1}) {
		t.Errorf("Russia is %v and Ukraine %v", r.Rings, u.Rings)
	}
}

// A source with both lands where no piece of Russia is Crimea has changed: it is refused.
func TestAMapWithNoCrimeaIsRefused(t *testing.T) {
	t.Parallel()
	if _, _, err := Make(drawn(square("RU", "Russia", "", 100), square("UA", "Ukraine", "", 30))); !errors.Is(err, ErrData) {
		t.Errorf("it is answered with %v", err)
	}
}
