package atlas_test

import (
	"fmt"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
)

// What the page asks for in these tests.
const (
	onMap atlas.Act = 1000 + iota
	onLand
	onThing
	onList
)

// madeOf are n things made in the tall country of the field, whose names take up to three lines,
// and one in the speck.
func madeOf(n int) words.MadeOn {
	at := field(nil)
	at.Lands[0].Names, at.Lands[1].Names, at.Lands[2].Names = []string{"Tall"}, []string{"Thin"}, []string{"Speck"}
	of := words.MadeOn{
		Outlines: at.Outlines, Words: "The numbers count what was made there: %d of %d.",
		World: geography.Extent{West: 0, South: 0, East: 10, North: 6, Squeeze: 1}, Near: geography.Extent{West: 0, South: 0, East: 3, North: 6, Squeeze: 1},
	}
	for i := range n {
		of.Things = append(of.Things, words.MadeThing{Name: strings.Repeat("Name ", 1+i%16), Date: strings.Repeat("A date ", 1+i%20), Country: "TALL"})
	}
	return of
}

// Every thing of a list is on one of its pages, once, whatever its length; the page asked for
// below the first is that of the one last looked at.
func TestWhereThingsWereMade(t *testing.T) {
	asks := atlas.MadeActs{Map: onMap, Land: onLand, Thing: onThing, List: onList}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p, at := painter(l, f.Fonts), atlas.For(l).Made()
		draw := func(of words.MadeOn, to words.MadeAt, page int) atlas.Drawn {
			h := words.Head{Title: "Where they were made"}
			s := p.Head(h)
			s.Made(of.Page(to, at.Rooms()), at, asks, page)
			return s.Finish(h)
		}
		for _, n := range []int{1, 60} {
			of, seen, last := madeOf(n), map[int]int{}, 0
			for page := 0; page <= last; page++ {
				d := draw(of, words.MadeAt{Land: "TALL"}, page)
				for _, i := range acts(d, onThing) {
					seen[i]++
				}
				for _, i := range acts(d, atlas.Turn) {
					last = max(last, i)
				}
				f.Fits(fmt.Sprintf("%d things, page %d", n, page), d)
			}
			for i := range n {
				if seen[i] != 1 {
					f.Errorf("of %d, thing %d is listed %d times", n, i, seen[i])
				}
			}
			if (n > 1) != (last > 0) {
				f.Errorf("%d things take %d pages", n, last+1)
			}
			d := draw(of, words.MadeAt{Land: "TALL", Last: n - 1}, -1)
			if shown := acts(d, onThing); shown[len(shown)-1] != n-1 {
				f.Errorf("of %d the page opens on %v", n, shown)
			}
			f.Fits("the last", d)
		}
		d := draw(madeOf(1), words.MadeAt{}, 0)
		if len(acts(d, onLand)) != 1 || len(acts(d, onMap)) != 2 || len(acts(d, onList)) != 2 {
			f.Errorf("the countries answer %v", d.Spots)
		}
		f.Fits("the countries", d)
		d = draw(madeOf(0), words.MadeAt{OffMap: true}, 0)
		f.Fits("nothing", d)
	})
}
