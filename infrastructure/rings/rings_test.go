package rings

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/packing"
	"remarkablepro-common/infrastructure/pinned"
)

const magic = "rings\n"

// opened reads what write wrote.
func opened(t *testing.T, write func(w *packing.Writer)) *packing.Reader {
	t.Helper()
	var w packing.Writer
	write(&w)
	raw, err := w.Packed(magic)
	if err != nil {
		t.Fatal(err)
	}
	r, err := packing.Open(raw, magic)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestWhatIsPackedIsUnpacked(t *testing.T) {
	t.Parallel()
	want := geography.Rings{
		geography.NewRing([]geography.Point{{X: -9000, Y: 4250}, {X: 9000, Y: 4250}, {X: 0, Y: -3000}}),
		geography.NewRing([]geography.Point{{X: 1, Y: 2}, {X: 3, Y: 2}, {X: 3, Y: 4}}),
	}
	r := opened(t, func(w *packing.Writer) { Pack(w, want) })
	if got := Unpack(r); r.Done() != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, %v", got, r.Done())
	}
}

// Damage of either kind is told of by the reader.
func TestDamagedRingsAreRefused(t *testing.T) {
	t.Parallel()
	for name, counts := range map[string][]int{"no corners": {1, 0}, "too many rings": {1 << 20}, "cut short": {1, 3, 5}} {
		r := opened(t, func(w *packing.Writer) {
			for _, n := range counts {
				w.Count(n)
			}
		})
		Unpack(r)
		if err := r.Done(); !errors.Is(err, packing.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func file(name, body string) File {
	return File{Name: name, Sum: pinned.Sum([]byte(body)), Body: []byte(body)}
}

// ranked is what Natural Earth says of a lake.
type ranked struct {
	Rank *float64 `json:"scalerank"`
}

const (
	lake   = `{"properties":{"scalerank":0},"geometry":{"type":"Polygon","coordinates":[[[1,1],[2.0071,1],[2.0072,1],[2,2],[1,1]]]}}`
	pond   = `{"properties":{"scalerank":4},"geometry":{"type":"Polygon","coordinates":[[[5,5],[6,5],[6,6],[5,5]]]}}`
	parts  = `{"properties":{},"geometry":{"type":"MultiPolygon","coordinates":[[[[1,1],[2.0071,1],[2,2],[1,1]]],[[[30,30],[30.001,30],[30.001,30.001],[30,30]]]]}}`
	broken = `{"properties":{},"geometry":{"type":"Polygon","coordinates":"x"}}`
)

func collection(features ...string) string {
	return `{"features":[` + strings.Join(features, ",") + `]}`
}

// Every corner lies on the grid, a ring met twice is kept once, a speck is
// left out, as is what is not wanted.
func TestRingsFromAFile(t *testing.T) {
	t.Parallel()
	var all Table
	large := func(r ranked) bool { return r.Rank != nil && *r.Rank < 1 }
	lakes, err := Collect(&all, file("lakes", collection(lake, pond)), large)
	if err != nil || !slices.Equal(lakes, []int{0}) {
		t.Fatalf("lakes %v, %v", lakes, err)
	}
	if want := []geography.Point{{X: 50, Y: 50}, {X: 100, Y: 50}, {X: 100, Y: 100}}; !slices.Equal(all.Rings()[0].Corners, want) {
		t.Errorf("the lake's corners are %v", all.Rings()[0].Corners)
	}
	land, err := Collect(&all, file("land", collection(parts, pond)), func(struct{}) bool { return true })
	if err != nil || !slices.Equal(land, []int{0, 1}) || len(all.Rings()) != 2 {
		t.Errorf("land %v of %d rings, %v", land, len(all.Rings()), err)
	}
}

func TestABadFileIsRefused(t *testing.T) {
	t.Parallel()
	for name, f := range map[string]File{"changed": {Name: "changed", Sum: "0", Body: []byte("{}")}, "no JSON": file("no JSON", "x"), "no shape": file("no shape", collection(broken))} {
		var all Table
		_, err := Collect(&all, f, func(struct{}) bool { return true })
		if err == nil || !strings.Contains(err.Error(), name) || errors.Is(err, pinned.ErrChanged) != (name == "changed") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
