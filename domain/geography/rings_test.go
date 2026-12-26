package geography

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
)

// square is a square of land, side degrees wide, its south-west corner at
// west, south.
func square(west, south, side int16) Ring {
	const u = UnitsPerDegree
	w, s, d := west*u, south*u, side*u
	return NewRing([]Point{{w, s}, {w + d, s}, {w + d, s + d}, {w, s + d}})
}

// Two lands: one with a hole in it, another that is its hole.
var (
	rings = Rings{square(20, 0, 10), square(24, 4, 2)}
	holed = rings.Land([]int{0, 1})
	hole  = rings.Land([]int{1})
)

// A land is in view wherever any of it is: its border, else its inside.
func TestWhatIsInView(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		box         Box
		holed, hole bool
	}{
		"everywhere":      {degrees(-180, -60, 180, 85), true, true},
		"far away":        {degrees(-10, 0, 0, 10), false, false},
		"across a border": {degrees(19, 1, 21, 2), true, false},
		"wholly inside":   {degrees(21, 1, 22, 2), true, false},
		"inside the hole": {degrees(24.5, 4.5, 25, 5), false, true},
	} {
		if got := rings.Meets(holed, c.box); got != c.holed {
			t.Errorf("%s: the land with a hole is in view: %v", name, got)
		}
		if got := rings.Meets(hole, c.box); got != c.hole {
			t.Errorf("%s: the hole is in view: %v", name, got)
		}
	}
	if none := rings.Land(nil); !math.IsInf(none.Box.West, 1) || rings.Meets(none, holed.Box) || rings.Holds(none, 0, 0) {
		t.Error("no rings make a land")
	}
}

func TestWhatHoldsAPlace(t *testing.T) {
	t.Parallel()
	for p, want := range map[Place][2]bool{{21, 1}: {true, false}, {25, 5}: {false, true}, {15, 5}: {false, false}, {31, 5}: {false, false}} {
		x, y := p.Units()
		if got := [2]bool{rings.Holds(holed, x, y), rings.Holds(hole, x, y)}; got != want {
			t.Errorf("at %v: %v, want %v", p, got, want)
		}
	}
	for _, l := range []Land{holed, hole} {
		if x, y := rings.Inside(l).Units(); !rings.Holds(l, x, y) {
			t.Errorf("a mark stands at %v, outside its land", rings.Inside(l))
		}
	}
}

func TestALineThroughABox(t *testing.T) {
	t.Parallel()
	b := Box{0, 0, 10, 10}
	for _, c := range []struct {
		p, q Point
		want bool
	}{{Point{-5, 5}, Point{15, 6}, true}, {Point{2, 2}, Point{3, 3}, true}, {Point{-5, 8}, Point{3, 14}, false}, {Point{-5, 20}, Point{15, 20}, false}, {Point{0, -5}, Point{0, 20}, true}} {
		if got := b.crossedBy(c.p, c.q); got != c.want {
			t.Errorf("%v to %v: %v", c.p, c.q, got)
		}
	}
	n := 0
	for range square(0, 0, 1).Sides() {
		if n++; n == 2 {
			break
		}
	}
	if n != 2 {
		t.Error("the sides go on once they are no longer wanted")
	}
}

// A map of a smaller part of the world has its own edges, shape and limit.
func TestAMapOfAPart(t *testing.T) {
	t.Parallel()
	north := Extent{West: -25, South: 34, East: 45, North: 72, Squeeze: 0.6, MostZoom: 2}
	f := north.On(north.Whole(), mapWidth, mapHeight)
	if b := f.Box(); !b.Holds(degrees(-25, 34, 45, 72)) || north.Whole().Middle != (Place{10, 53}) {
		t.Errorf("it holds %v about %v", b, north.Whole().Middle)
	}
	if !near(f.perLon/f.perLat, north.Squeeze) {
		t.Errorf("a degree is %v by %v pixels", f.perLon, f.perLat)
	}
	if v := north.Usable(View{Middle: Place{-99, 19}, Zoom: 5}); v != (View{Place{-25, 34}, 2}) {
		t.Errorf("a view of elsewhere is %+v", v)
	}
	if v := north.Round(degrees(12, 41, 13, 42), mapWidth, mapHeight); v.Zoom != north.MostZoom {
		t.Errorf("a small land is shown in %+v", v)
	}
}

// Files on readers' tablets hold views in this form.
func TestAViewAsAFileHasIt(t *testing.T) {
	t.Parallel()
	const kept = `{"Middle":{"Lon":12.5,"Lat":41.9},"Zoom":3}`
	raw, err := json.Marshal(View{rome, 3})
	if err != nil || string(raw) != kept {
		t.Errorf("kept as %s, %v", raw, err)
	}
}

func TestTheSidesInABox(t *testing.T) {
	t.Parallel()
	var got []Point
	for p, q := range rings.SidesIn(holed, degrees(19, -1, 21, 3)) {
		got = append(got, p, q)
	}
	const w, s, n = 20 * UnitsPerDegree, 0, 10 * UnitsPerDegree
	if want := []Point{{w, n}, {w, s}, {w, s}, {w + n, s}}; !slices.Equal(got, want) {
		t.Errorf("sides %v, want %v", got, want)
	}
}
