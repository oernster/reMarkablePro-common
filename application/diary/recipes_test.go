package diary_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit/ledger"
)

// FromHeld: a copy of a recipe held in the app is the reader's own. What it weighs in grams is in grams; cups
// stay cups.
func TestCopyingARecipe(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	r.Tap("Copy one held here", "Plain fudge")
	e, _ := r.kept(7)
	want := []record.Ingredient{{Name: "Sugar", Grams: "500"}, {Name: "Milk", Grams: "1500"}, {Name: "2 cups butter"}, {Name: "a pinch of salt"}}
	if !slices.Equal(e.Lines, want) || e.Words[diary.Name].Typed != "Plain fudge" {
		t.Errorf("the copy is %+v", e)
	}
	r.Sees("Begun from Plain fudge", "2,000 g", "Not counted: 2 things with no weight yet.")
	if !r.Offers("The one held here") || r.Offers("Plain fudge") {
		t.Error("the way to the recipe held here is called as the copy is")
	}
	if r.at(4); !r.Offers("Plain fudge") {
		t.Error("a recipe of another name does not lead to the one it was begun from by its name")
	}
}

// An ingredient is added, changed and taken out; one that is not there any more leads to those that are.
func TestIngredients(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(4)
	r.Tap("Add an ingredient").Types("Cocoa").Sees("Cocoa").Tap("How much").Types("40").Tap("The price of a kilogram").Types("9.50").Sees("9.50 a kg: 0.38")
	r.Tap("Back to it", "Cocoa", "What it is").Types("Cocoa powder").Tap("Done").Sees("Cocoa powder", "40 g").Tap("Cocoa powder", "Take it out").Misses("Cocoa")
	r.Tap("Add an ingredient").Types("")
	if e, _ := r.kept(4); len(e.Lines) != 3 || r.At != r.Page(e) {
		t.Errorf("%+v; the reader is at %v", e.Lines, r.At)
	}
}

// What went into a batch without a recipe is written on a page of its own.
func TestWhatWentIn(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(6)
	r.Tap("What went in").Sees("Nothing written down yet").Tap("Add an ingredient").Types("Sugar").Tap("Done").Sees("Sugar")
	if r.At.View != diary.LinesView {
		t.Errorf("the reader is at %v", r.At)
	}
	r.Tap("Sugar", "Take it out").Sees("Nothing written down yet")
}

// A recipe with more in it than its page holds has them on their own; a batch of it counts them.
func TestALongRecipe(t *testing.T) {
	t.Parallel()
	long := ledger.Full()[3]
	for no := range 13 {
		long = long.Holding(no, record.Ingredient{Name: "Thing " + string(rune('A'+no)), Grams: "10"})
	}
	r := open(t, long).at(4)
	r.Sees("13 things").Tap("What goes in").Sees("Thing A").Misses("Thing M")
	if got := diary.SaysLines(long); got != "13 things went in." {
		t.Errorf("it says %q", got)
	}
}

// A batch begins with the recipe as it is; changing the recipe later leaves the batch as it was.
func TestABatchOfARecipe(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(4)
	r.Tap("Make a batch")
	batch, _ := r.kept(7)
	if batch.Sort != ledger.Batch || batch.Refs[diary.OfRecipe] != 4 || len(batch.Lines) != 3 || batch.Facts[diary.Pieces] != "36" || batch.Day != ledger.Today {
		t.Fatalf("the batch is %+v", batch)
	}
	page := r.at(4).Leaf()
	r.Writes("Its name", ledger.Stroke(0, 0))
	r.Do(page.Foot[1].Act) // the page as it was drawn before the pen wrote on it
	if of, _ := r.kept(8); len(of.Words[diary.Name].Strokes) != 1 {
		t.Errorf("the batch lacks what the pen wrote last: %+v", of)
	}
	r.at(4).Tap("Sugar", "Take it out")
	if now, _ := r.kept(7); len(now.Lines) != 3 {
		t.Errorf("the batch is now %+v", now.Lines)
	}
}

// Three times over, 500 g are 1500 g and 2 cups are 6 cups; a pinch stays a pinch. It is kept as another.
func TestMakingMore(t *testing.T) {
	t.Parallel()
	of := ledger.Full()[3].Holding(3, record.Ingredient{Name: "a pinch of salt"}).Holding(4, record.Ingredient{Name: "a good deal of something with a very long name indeed, chopped"})
	r := open(t, of).at(4)
	r.Tap("Make more or less", "3").Sees("Sugar, 500 g", "1500 g", "6 cups butter", "as you wrote it", "a good deal of something with a very…").Tap("Keep it as another recipe")
	made, _ := r.kept(5)
	if made.Words[diary.Name].Typed != "Fudge, 3 times" || made.Lines[0].Grams != "1500" || made.Facts[diary.Pieces] != "" {
		t.Errorf("made more it is %+v", made)
	}
}

// 500 g at 2.00 a kilogram and 150 g at 1.20 cost 1.18: 0.033 for each of 36 pieces, 1.18 for one of one.
func TestCosts(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(5)
	r.Tap("What it cost").Sees("The batch", "1.18", "One of 36 pieces", "0.033").Misses("not known")
	r.Tap("Pieces").Types("1").Tap("What it cost").Sees("One piece")
	r.Tap("Clear the prices").Sees("No price is known yet").Misses("Clear the prices")
	r.at(4).Tap("What it costs").Sees("without 2 cups butter", "weight not known", "The weight of 2 cups butter is not known", "cost more than this")
	wordy := ledger.Full()[3]
	wordy.Lines[2].Name = strings.Repeat("a very long name ", 4)
	open(t, wordy).at(4).Tap("What it costs").Sees("The batch, without 1 thing", "of 1 thing is not known")
	many := ledger.Full()[3]
	for no, name := range []string{"Salt", "Rum", "Nuts"} {
		many = many.Holding(3+no, record.Ingredient{Name: name, Grams: "5"})
	}
	of := open(t, many).at(4)
	of.Tap("What it costs").Sees("without 4 things", "price not known", "The price or the weight of 4 things")
	open(t, ledger.Full()[3].Holding(2, record.Ingredient{Name: "Butter", Grams: "50"})).at(4).Tap("What it costs").Sees("The price of butter is not known")
}

// Sums have a comma before each three figures.
func TestWeightsInWords(t *testing.T) {
	t.Parallel()
	for sum, want := range map[float64]string{5: "5 g", 1234.56: "1,234.6 g", 1234567: "1,234,567 g"} {
		if got := diary.Grams(sum); got != want {
			t.Errorf("%v is %q", sum, got)
		}
	}
}

// A copy has every entry with a table for each sort; brought back in it adds nothing.
func TestACopy(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	r.Tap("A copy", "Write a copy").Sees("Written today", "6 entries")
	if len(r.Copies.Kept["2026-03-14"]) != 6 {
		t.Fatalf("copied are %+v", r.Copies.Kept)
	}
	rows := func(file string) [][]string {
		i := slices.IndexFunc(r.Copies.Tables, func(of diary.Table) bool { return of.File == file })
		return r.Copies.Tables[i].Rows
	}
	for file, want := range map[string]string{
		"tastings.csv": "1|2026-03-13|Plain dark|Dark|Aland|70%||by hand|5|berry and honey", "recipes.csv": "4|2026-03-10|Fudge|by hand|36|Sugar 500 g, Milk 150 g, 2 cups butter.", diary.LogsFile: "5|Fudge, first go|0|20",
	} {
		if got := strings.Join(rows(file)[1], "|"); got != want {
			t.Errorf("%s says %q", file, got)
		}
	}
	r.Tap("Bring a copy in").Sees("The copy of 14 March 2026", "Nothing in it is new").Misses("Add the new ones")
}

// A copy that somebody gave another name is called by it.
func TestACopyOfAnotherName(t *testing.T) {
	t.Parallel()
	r := open(t)
	r.Copies.Kept = map[string][]record.Entry{"from before": ledger.Full()}
	r.Tap("Bring a copy in").Sees("The copy of from before", "6 entries")
}

// Of a copy only what is not here comes in; what is here with other words stays, the other beside it. What
// an entry points to is found under its new number.
func TestBringingACopyIn(t *testing.T) {
	t.Parallel()
	full := ledger.Full()
	r := open(t, full[0].Rated(2), record.Entry{No: 4, Sort: ledger.Tasting, Day: ledger.Today}.Rated(1))
	r.Copies.Kept = map[string][]record.Entry{"2026-03-13": full, "2026-03-01": nil}
	r.Tap("A copy", "Bring a copy in").Sees("Nothing has been added yet.", "One tasting is here with other words, 'Plain dark'.").Tap("Another copy").Sees("The copy of 1 March 2026").Tap("Another copy", "Add the new ones")
	if len(r.Store.All) != 8 {
		t.Fatalf("there are now %+v", r.Store.All)
	}
	var from, batch, recipe record.Entry
	for _, e := range r.Store.All {
		switch {
		case e.Copied:
			from = e
		case len(e.Log) > 0:
			batch = e
		case e.Sort == ledger.Recipe:
			recipe = e
		}
	}
	if from.Rating != 5 || r.entry(1).Rating != 2 || recipe.No == 0 || batch.Refs[diary.OfRecipe] != recipe.No {
		t.Errorf("the other is %+v, the batch %+v of %d", from, batch, recipe.No)
	}
	r.Tap("A copy", "Bring a copy in").Sees("Nothing in it is new")
}

// An entry without a name of its own goes by what stands for it: changed, it comes in beside the one here and says
// so. Two of one day with no name at all are never taken for one.
func TestACopyOfWhatHasNoName(t *testing.T) {
	t.Parallel()
	stands := record.Entry{No: 1, Sort: ledger.Tasting, Day: ledger.Today}.With(ledger.Hidden, "Walnut").Rated(2)
	bare := record.Entry{No: 2, Sort: ledger.Tasting, Day: ledger.Today}.Rated(2)
	r := open(t, stands, bare)
	r.Copies.Kept = map[string][]record.Entry{"2026-03-13": {stands.Rated(5), bare.Rated(5)}}
	r.Tap("A copy", "Bring a copy in").Sees("One tasting is here with other words, 'Walnut'.").Tap("Add the new ones")
	if a, b := r.Called(r.entry(3)), r.entry(4); a != "Walnut, from the copy" || b.Copied {
		t.Errorf("they are called %q and %+v", a, b)
	}
}

// An ingredient that was weighed and never named is spoken of all the same.
func TestAnIngredientWithoutAName(t *testing.T) {
	t.Parallel()
	e := record.Entry{No: 1, Sort: ledger.Recipe, Day: ledger.Today, Lines: []record.Ingredient{{Grams: "20"}, {Name: "Milk", Grams: "150", Price: "1.2"}}}
	r := open(t, e)
	r.At = r.Link(diary.CostView, 1, "")
	r.Sees("Something unnamed, 20 g", "The batch, without something unnamed", "The price of something unnamed is not known")
	r.At = r.Link(diary.ScaleView, 1, "0")
	r.Sees("Something unnamed, 20 g")
}

// What is here already is left alone while what is new comes in.
func TestACopyWithSomeNew(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()[0])
	r.Copies.Kept = map[string][]record.Entry{"2026-03-13": ledger.Full()[:2]}
	r.Tap("A copy", "Bring a copy in").Misses("with other words").Tap("Add the new ones")
	if len(r.Store.All) != 2 {
		t.Errorf("there are now %+v", r.Store.All)
	}
}

// A recipe of the reader's own begins empty and was begun from none.
func TestARecipeOfOnesOwn(t *testing.T) {
	t.Parallel()
	r := open(t)
	r.Do(r.Beginning(ledger.Recipe))
	r.Misses("Begun from", "Make a batch").Tap("Add an ingredient").Types("Sugar").Sees("Sugar")
}

// Several with other words are counted with one of them named.
func TestSeveralThatDiffer(t *testing.T) {
	t.Parallel()
	full := ledger.Full()
	r := open(t, full[0].Rated(2), full[4].Rated(1))
	r.Copies.Kept = map[string][]record.Entry{"2026-03-13": full}
	r.Tap("A copy", "Bring a copy in").Sees("2 entries are here with other words, 'Plain dark' among them")
}

// A copy that is not there, not whole or that cannot be written is told with what to do.
func TestCopiesThatFail(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	r.Tap("A copy", "Bring a copy in").Sees("There is no copy here", "/somewhere/copies").Tap("Try again").Sees("There is no copy here").Tap("Leave it")
	r.Copies.Err = ledger.ErrFull
	r.Tap("Write a copy").Sees("The copy could not be written").Tap("Leave it", "Bring a copy in").Sees("There is no copy here").Tap("Leave it")
	r.Copies.Err, r.Copies.Kept = nil, map[string][]record.Entry{"2026-03-13": ledger.Full()}
	r.Copies.Bad = &diary.Broken{File: diary.EntriesFile, Where: "line 7", Found: "the end of the file"}
	r.Tap("Bring a copy in").Sees("This copy is not whole", "line 7", "the end of the file").Misses("What is wanted").Tap("Try again").Sees("This copy is not whole")
	r.Copies.Bad = nil
	r.Tap("Try again").Sees("What would happen")
	if n := len(r.Store.All); n != 6 {
		t.Errorf("there are now %d entries", n)
	}
}

// An empty diary has nothing to copy out.
func TestNothingToCopy(t *testing.T) {
	t.Parallel()
	r := open(t)
	r.At = r.Link(diary.CopyView, 0, "")
	if r.Offers("Write a copy") || !r.Offers("Bring a copy in") {
		t.Error("a copy of nothing is offered")
	}
}

// Of eleven others the count is in figures; the best are first.
func TestManyEntries(t *testing.T) {
	t.Parallel()
	var all []record.Entry
	for no := 1; no <= 12; no++ {
		all = append(all, record.Entry{No: no, Sort: ledger.Tasting, Day: dates.Date{Year: 2025, Month: 1, Day: no}}.Rated(1+no%5).Writing(diary.Name, ink.Words{Typed: "One"}))
	}
	r := open(t, append(all, ledger.Full()[3])...)
	r.at(1).Tap("Delete").Sees("Your 11 other tastings and your recipe.")
	if best := diary.ByRating(r.All(ledger.Tasting)); best[0].Rating != 5 || best[11].Rating != 1 {
		t.Errorf("sorted they are %+v", best)
	}
	r.At = leaves.At(ledger.Mine, ledger.Tasting, "12")
	if of := r.Leaf(); of.Before.Does() || !of.After.Does() {
		t.Error("the latest has one before it")
	}
}
