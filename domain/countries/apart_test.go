package countries

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/geography"
)

// A land that has letters of its own leaves the country that governs it; what lies elsewhere
// stays, another country in the same place too; the map it was made from is as it was.
func TestLandsAreShownApart(t *testing.T) {
	t.Parallel()
	rings := geography.Rings{square(0, 45, 5), square(-54, 3, 2), square(20, 78, 2), square(-9, 71, 0), square(8, 60, 3), square(-53, 5, 1), square(40, 2, 2), square(44, 8, 2)}
	o := NewOutlines(rings, []Land{
		{Code: "FR", Names: []string{"France"}, Land: rings.Land([]int{0, 1})},
		{Code: "NO", Land: rings.Land([]int{2, 3, 4})},
		{Code: "SR", Land: rings.Land([]int{5})},
		{Code: "NL", Land: rings.Land([]int{0})},
		{Code: "SO", Land: rings.Land([]int{6})},
		{Names: []string{"Somaliland"}, Land: rings.Land([]int{7})},
		{Names: []string{"Elsewhere"}, Land: rings.Land([]int{7})},
	})
	got := o.Apart()
	for code, want := range map[string][]int{"FR": {0}, "GF": {1}, "NO": {4}, "SJ": {2, 3}, "SR": {5}, "NL": {0}} {
		l := got.Land(code)
		if l == nil || !slices.Equal(l.Rings, want) || l.Box != rings.Land(want).Box {
			t.Errorf("%s is %+v, want the rings %v", code, l, want)
		}
	}
	if got.Land("BQ") != nil || len(got.Lands) != len(o.Lands)+2 {
		t.Errorf("%d lands are shown", len(got.Lands))
	}
	if got.Land("SO").Rings[0] != 6 || got.Lands[5].Code != "SO" || got.Lands[6].Code != "" || o.Lands[5].Code != "" {
		t.Error("a land with no letters is not counted with its country")
	}
	if !slices.Equal(o.Land("FR").Rings, []int{0, 1}) {
		t.Error("the map it was made from is changed")
	}
}
