package atlas_test

import (
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
)

// Up to three buttons between the arrows are as wide as each other in both layouts for an app that asks
// for it; the last always keeps room for what comes of asking for an article.
func TestSteppedButtonsAreEqual(t *testing.T) {
	t.Parallel()
	const equal, says = 3, 370
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		for n := 1; n <= equal+1; n++ {
			for _, even := range []bool{true, false} {
				g := atlas.For(l)
				g.EvenButtons = even
				_, _, strip := g.Stepped(n)
				first, last := strip[0].Dx(), strip[n-1].Dx()
				if even && n <= equal && max(first, last)-min(first, last) > 1 || last < says {
					t.Errorf("%v, even %v: of %d buttons the first is %d wide and the last %d", l, even, n, first, last)
				}
			}
		}
	}
}
