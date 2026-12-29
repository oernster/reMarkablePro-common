package compendium_test

import (
	"slices"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/testkit/leafkit/larder"
)

// facts are the rows of facts of a column, whatever they stand in.
func facts(of []leaves.Block) (out [][2]string) {
	for _, b := range of {
		if f, is := b.(leaves.Facts); is {
			out = append(out, f.Rows...)
		}
	}
	return out
}

// What an app says of a recipe stands over its book in both layouts of every recipe; without it nothing changes.
func TestWhatAnAppSaysOverTheBook(t *testing.T) {
	t.Parallel()
	p := larder.New().Pages
	said := [2]string{"Holds", "milk and whatever else the lines of this recipe name, so long that it takes a second line"}
	for _, r := range p.Of.Recipes.All() {
		before, _ := p.Recipe(r.ID, 0)
		if slices.Contains(facts(before.Tall), said) {
			t.Errorf("%s says it unasked", r.ID)
		}
	}
	p.Also = func(*almanac.Recipe) [][2]string { return [][2]string{said} }
	for _, r := range p.Of.Recipes.All() {
		wide, tall := false, false
		for from := 0; ; from++ {
			of, _ := p.Recipe(r.ID, from)
			for _, c := range of.Wide {
				wide = wide || slices.Contains(facts(c.Blocks), said)
			}
			if rows := facts(of.Tall); len(rows) > 0 && rows[0] == said {
				tall = true
			}
			if from+1 >= of.Listing.Rows {
				break
			}
		}
		if !wide || !tall {
			t.Errorf("%s says it in landscape %v and over its book in portrait %v", r.ID, wide, tall)
		}
	}
}

// An app may write whose the words and the photographs are in a way of its own, on every page.
func TestWhoseInAnAppsOwnWords(t *testing.T) {
	t.Parallel()
	p := larder.New().Pages
	const said = "in the app's own words"
	p.Whose = func([]cited.Words, []*gallery.Photograph) string { return said }
	if got := p.Credit(nil); got != said {
		t.Errorf("it says %q", got)
	}
}
