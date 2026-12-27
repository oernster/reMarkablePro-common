package countries

import (
	"testing"

	"remarkablepro-common/domain/geography"
)

// square is a square of land, side degrees wide, its south-west corner at west, south.
func square(west, south, side int16) geography.Ring {
	const u = geography.UnitsPerDegree
	w, s, d := west*u, south*u, side*u
	return geography.NewRing([]geography.Point{{X: w, Y: s}, {X: w + d, Y: s}, {X: w + d, Y: s + d}, {X: w, Y: s + d}})
}

// Three lands: one with an island close to it and another across the sea, a second beside it
// and one with no code; a fourth has the code of the first.
func outlines() *Outlines {
	rings := geography.Rings{square(0, 0, 40), square(41, 10, 5), square(100, 0, 10), square(60, 0, 2), square(0, 50, 2)}
	return NewOutlines(rings, []Land{{Code: "a", Land: rings.Land([]int{1, 0, 2})}, {Code: "b", Land: rings.Land([]int{3})}, {Land: rings.Land([]int{4})}, {Code: "a"}})
}

func TestALandIsFoundByItsCode(t *testing.T) {
	t.Parallel()
	o := outlines()
	if got := o.Land("a"); got != &o.Lands[0] {
		t.Errorf("found %v", got)
	}
	if o.Land("c") != nil || o.Land("") != nil {
		t.Error("found a land that has no such code")
	}
}

// A tap on a land finds it; one just off a small land finds that where it is wanted.
func TestWhatLiesAtAPlace(t *testing.T) {
	t.Parallel()
	o := outlines()
	all := func(string) bool { return true }
	for _, c := range []struct {
		at     geography.Place
		wanted func(string) bool
		want   *Land
	}{
		{geography.Place{Lon: 20, Lat: 20}, all, &o.Lands[0]},
		{geography.Place{Lon: 105, Lat: 5}, all, &o.Lands[0]},
		{geography.Place{Lon: 62.5, Lat: 1}, all, &o.Lands[1]},
		{geography.Place{Lon: 62.5, Lat: 1}, func(code string) bool { return code == "a" }, nil},
		{geography.Place{Lon: 1, Lat: 51}, all, &o.Lands[2]},
		{geography.Place{Lon: 80, Lat: 40}, all, nil},
	} {
		if got := o.At(c.at, 1, c.wanted); got != c.want {
			t.Errorf("at %v there is %v", c.at, got)
		}
	}
}

// A country is shown without its lands across the sea.
func TestTheMainPartOfALand(t *testing.T) {
	t.Parallel()
	o := outlines()
	const u = geography.UnitsPerDegree
	if got, want := o.Main(&o.Lands[0]), (geography.Box{West: 0, South: 0, East: 46 * u, North: 40 * u}); got != want {
		t.Errorf("its main part is %v, not %v", got, want)
	}
}
