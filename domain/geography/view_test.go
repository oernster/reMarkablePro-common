package geography

import (
	"math"
	"testing"
)

// A map of the world from the far north to the 60th parallel south, on a
// tablet held in landscape.
const mapWidth, mapHeight = 2160, 1088

var world = Extent{West: -180, South: -60, East: 180, North: 85, Squeeze: 0.8, MostZoom: 5}

// on is v on that map.
func on(v View) Frame { return world.On(v, mapWidth, mapHeight) }

// degrees is a box in degrees.
func degrees(w, s, e, n float64) Box {
	const u = UnitsPerDegree
	return Box{w * u, s * u, e * u, n * u}
}

var rome = Place{12.5, 41.9}

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// The whole world fills the map's width, from 85 north to 60 south.
func TestTheWholeWorld(t *testing.T) {
	t.Parallel()
	f := on(world.Whole())
	if x, y := f.Pixel(Place{-180, 0}); !near(x, 0) || y < 0 || y > mapHeight {
		t.Errorf("the west edge is at %v, %v", x, y)
	}
	if x, _ := f.Pixel(Place{180, 0}); !near(x, mapWidth) {
		t.Errorf("the east edge is at %v", x)
	}
	if _, y := f.Pixel(Place{0, 85}); y < 0 || y > 1 {
		t.Errorf("85 north is at %v", y)
	}
	if b := f.Box(); !b.Holds(degrees(-180, -60, 180, 85)) {
		t.Errorf("the map holds %v", b)
	}
	// A narrower map shows it whole too, with room to spare.
	if b := world.On(world.Whole(), mapWidth/2, mapHeight).Box(); !b.Holds(degrees(-180, -60, 180, 85)) {
		t.Errorf("half the width holds %v", b)
	}
}

// Zooming doubles the scale about a place, within its limits.
func TestZoom(t *testing.T) {
	t.Parallel()
	v, ok := world.Zoomed(world.Whole(), 1, rome)
	if !ok || v.Zoom != 1 || v.Middle != rome {
		t.Fatalf("zoomed to %+v, %v", v, ok)
	}
	for range world.MostZoom - 1 {
		v, _ = world.Zoomed(v, 1, rome)
	}
	if _, ok := world.Zoomed(v, 1, rome); ok {
		t.Error("the closest view zooms closer")
	}
	if _, ok := world.Zoomed(world.Whole(), -1, rome); ok {
		t.Error("the whole world zooms out")
	}
	f := on(v)
	if x, y := f.Pixel(rome); !near(x, mapWidth/2) || !near(y, mapHeight/2) {
		t.Errorf("Rome is at %v, %v", x, y)
	}
	whole := on(world.Whole())
	if !near(f.perLon, 32*whole.perLon) {
		t.Errorf("the closest view is %v times the world's scale", f.perLon/whole.perLon)
	}
	if !near(f.perLon/f.perLat, math.Cos(rome.Lat*math.Pi/180)) {
		t.Errorf("a degree is %v by %v pixels", f.perLon, f.perLat)
	}
	if got := f.Place(f.Pixel(Place{13, 42})); !near(got.Lon, 13) || !near(got.Lat, 42) {
		t.Errorf("there and back gives %v", got)
	}
	if x, y := f.Corner(Point{650, 2100}); !near(x, mapWidth/2+f.perLon/2) || !near(y, mapHeight/2-f.perLat/10) {
		t.Errorf("a corner is at %v, %v", x, y)
	}
	if north := on(View{Place{0, 85}, world.MostZoom}); north.perLon/north.perLat < leastSqueeze-0.01 {
		t.Error("the far north is drawn without a limit to its height")
	}
}

// A drag moves the map by its own length and stops at the world's
// edge.
func TestDrag(t *testing.T) {
	t.Parallel()
	f := on(View{rome, 3})
	x0, _ := f.Pixel(rome)
	if x, _ := on(world.Dragged(f, -300, 0)).Pixel(rome); !near(x, x0-300) {
		t.Errorf("Rome went from %v to %v", x0, x)
	}
	far := on(world.Dragged(f, mapWidth*100, mapHeight*100)).Box()
	if !near(far.West/UnitsPerDegree, -180) || !near(far.North/UnitsPerDegree, 85) {
		t.Errorf("dragged past the edge the map holds %v", far)
	}
	if v := world.Dragged(on(world.Whole()), 500, 500); v != world.Whole() {
		t.Errorf("the whole world was dragged to %+v", v)
	}
}

// A land found is all in view, as close as that allows.
func TestALandIsShownWhole(t *testing.T) {
	t.Parallel()
	b := degrees(5, 36, 19, 47)
	v := world.Round(b, mapWidth, mapHeight)
	if !on(v).Box().Holds(b) {
		t.Errorf("%+v does not hold it", v)
	}
	if closer, ok := world.Zoomed(v, 1, v.Middle); ok && on(closer).Box().Holds(b) {
		t.Errorf("%+v could be closer", v)
	}
	if got := world.Round(degrees(-180, 50, 180, 80), mapWidth, mapHeight); got != world.Whole() {
		t.Errorf("one all the way round is shown in %+v", got)
	}
}

// A view read from a damaged file is still a view.
func TestAViewIsHeldWithinItsExtent(t *testing.T) {
	t.Parallel()
	if v := world.Usable(View{Place{500, -500}, 99}); v != (View{Place{180, -60}, world.MostZoom}) {
		t.Errorf("got %+v", v)
	}
	if v := world.Usable(View{Middle: Place{math.NaN(), 0}}); v != world.Whole() {
		t.Errorf("got %+v", v)
	}
}

// An extent has what is within its edges; the middle of a box is a place.
func TestWhatAnExtentHas(t *testing.T) {
	t.Parallel()
	for p, want := range map[Place]bool{rome: true, {180, 85}: true, {0, 86}: false, {0, -61}: false, {181, 0}: false, {-181, 0}: false} {
		if world.Has(p) != want {
			t.Errorf("%v is within: %v", p, !want)
		}
	}
	if m := degrees(10, 40, 20, 50).Middle(); m != (Place{15, 45}) {
		t.Errorf("the middle is %v", m)
	}
}
