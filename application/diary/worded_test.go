package diary_test

import (
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit/ledger"
)

// An app that makes other things than pieces has its own words for them and for what does not grow with a recipe.
func TestTheWordsOfAnApp(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(5)
	r.Recipes.Piece, r.Recipes.Many, r.Recipes.Fixed, r.Short = "loaf", "loaves", "Times and temperatures", "Ours"
	r.Tap("What it cost").Sees("One of 36 loaves").Tap("Loaves").Types("1").Tap("What it cost").Sees("One loaf").Misses("piece")
	r.at(4).Tap("Make more or less").Sees("Times and temperatures do not grow").Misses("pans").Tap("Back to it")
	if way := r.Homeward(); way.Label != "Ours" || way.Act.Link != r.Home() {
		t.Errorf("the way home is %+v", way)
	}
}

// What one piece cost is not told while the price of something in it is missing.
func TestAPieceOfAnUnknownSum(t *testing.T) {
	t.Parallel()
	open(t, ledger.Full()...).at(4).Tap("What it costs").Sees("The batch, without 2 cups butter", "1.18", "One of 36 pieces", "not worked out").Misses("0.033")
}

// Whether an ingredient is whole or ground is told beside its name, with a weight or without.
func TestTheFormOfAnIngredient(t *testing.T) {
	t.Parallel()
	e := record.Entry{}.Holding(0, record.Ingredient{Name: "Cumin", Form: "ground", Grams: "12"}).Holding(1, record.Ingredient{Name: "Mace", Form: "whole"}).Holding(2, record.Ingredient{Name: "Salt", Grams: "5"})
	if got, want := diary.SaysLines(e), "Cumin, ground, 12 g, Mace, whole, Salt 5 g."; got != want {
		t.Errorf("they are %q", got)
	}
}

// The page that asks before an entry is deleted names what was written, measured and chosen, the first few of many, with
// a name by hand as it was written.
func TestWhatGoesIsNamed(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(1)
	r.Tap("Delete").Sees("What you measured", "cocoa", "What you chose", "kind and origin", "A copy never holds the pages under Notes.")
	many := ledger.Full()[1]
	sort := r.SortOf(ledger.Tasting)
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		sort.Fields = append(sort.Fields, record.Field{ID: id, Name: "Part " + id, Kind: record.Figure})
		many = many.With(id, "1")
	}
	r = open(t, many)
	was := ledger.Sorts
	r.Sorts = append([]diary.Sort{sort}, was[1:]...)
	r.at(2).Tap("Delete").Sees("part a, part b, part c, part d and 2 more")
	name, by := r.Leaf().Tall[0].(leaves.Name)
	if !by || len(name.Hand) != 1 || name.Under != "12 March 2026" {
		t.Errorf("it is headed %+v", r.Leaf().Tall[0])
	}
}

// Over a page about something of an entry its name stands as it was given: by hand, typed or not at all.
func TestEntitled(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	if of := r.Entitled(r.entry(2), "its log"); len(of.Hand) != 1 || of.Name != "" || of.Under != "its log" {
		t.Errorf("by hand it is %+v", of)
	}
	if of := r.Entitled(r.entry(1), ""); of.Name != "Plain dark" || of.Hand != nil {
		t.Errorf("typed it is %+v", of)
	}
	if of := r.Entitled(r.entry(3), ""); of.Name != "The tasting of 11 March 2026" {
		t.Errorf("without one it is %+v", of)
	}
	accented := record.Entry{No: 9, Sort: ledger.Recipe, Day: ledger.Today}.Writing(diary.Name, ink.Words{Typed: "éclairs"})
	if of := r.Entitled(accented, ""); of.Name != "Éclairs" {
		t.Errorf("an accented one is %+v", of)
	}
}

// A row of a list has the first line alone of what fills a box.
func TestARowHasOneLine(t *testing.T) {
	t.Parallel()
	r := open(t)
	two := ink.Words{Strokes: append(ledger.Stroke(0, 0).Strokes, ledger.Stroke(0, 300).Strokes...)}
	e := record.Entry{No: 1, Sort: ledger.Tasting, Day: ledger.Today}.Writing(diary.Name, two).Writing("taste", two)
	row := r.Kept([]record.Entry{e}, "taste", r.Opens)[0]
	if len(row.Name.Strokes) != 1 || len(row.Says.Strokes) != 1 || len(e.Words["taste"].Strokes) != 2 {
		t.Errorf("the row is %+v", row)
	}
}
