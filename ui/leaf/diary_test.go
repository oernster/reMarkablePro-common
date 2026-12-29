package leaf_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/leaf"
)

func ledgerOf(all ...record.Entry) *ledger.Book {
	return ledger.Open(&ledger.Store{All: all}, &ledger.Copies{})
}

// Every page of a diary holds its words in both layouts and leads somewhere: a full one, an empty one and
// one with the longest of everything that can be entered.
func TestEveryPageOfADiary(t *testing.T) {
	long := ledger.Full()
	const most = 60
	words := strings.Repeat("Wmmmmmmmmmmmmm ", most/15)[:most-1]
	for i, e := range long {
		w := e.Words[diary.Name]
		if e.Sort != ledger.Tasting {
			for no := range 20 {
				e = e.Holding(no, record.Ingredient{Name: words, Grams: "99999.5", Price: "999999.99"})
			}
			for no := range 4 {
				e = e.Holding(no, record.Ingredient{Name: words})
			}
		}
		w.Typed = words
		long[i] = e.Writing(diary.Name, w)
	}
	for name, b := range map[string]*ledger.Book{"full": ledgerOf(ledger.Full()...), "empty": ledgerOf(), "long": ledgerOf(long...)} {
		t.Run(name, func(t *testing.T) {
			leafkit.Crawl{Book: b, Name: about.Title, Motto: motto, Kinds: []string{diary.Yours}, Least: 2}.Everywhere(t)
		})
	}
}

// The pages of a diary look as they did when they were reviewed.
func TestThePagesOfADiary(t *testing.T) {
	t.Parallel()
	b := ledgerOf(ledger.Full()...)
	one := func(no int) record.Entry { e, _ := b.Numbered(no); return e }
	for name, at := range map[string]leaves.Link{
		"own-home": b.Home(), "own-tasting": b.Page(one(1)), "own-recipe": b.Page(one(4)), "own-typing": b.Link(diary.TypeView, 1, diary.Name), "own-figure": b.Link(diary.FigureView, 1, "cocoa"),
		"own-choice": b.Link(diary.ChoiceView, 1, "origin"), "own-day": b.Link(diary.DayView, 1, "on"), "own-cost": b.Link(diary.CostView, 5, ""), "own-scale": b.Link(diary.ScaleView, 4, "1"), "own-pick": b.Picking(ledger.Tasting, "1,2"),
		"own-side": b.Link(ledger.Side, 0, "1,2,3"), "own-copy": b.Link(diary.CopyView, 0, ""), "own-remove": b.Link(diary.RemoveView, 5, ""), "own-line": b.Link(diary.LineView, 4, "2"),
	} {
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			t.Run(name+"-"+string(l), func(t *testing.T) {
				t.Parallel()
				d := leafkit.Desk(b, &testkit.Kept[dials.Set]{})
				d.Do(leaves.To(at))
				testkit.Golden(t, name+"-"+string(l), leaf.Shown(d, painter(t, l), "").Frame)
			})
		}
	}
}
