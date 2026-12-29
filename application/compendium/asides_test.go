package compendium_test

import (
	"slices"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/testkit/leafkit/larder"
)

// What an app says of a recipe stands under its words on every page of it, after what is said of an old one; the words
// are parted into no fewer pages for it.
func TestWhatAnAppSaysOfARecipe(t *testing.T) {
	t.Parallel()
	const said = "The times are the recipe's own."
	plain := larder.New().Pages
	with := plain
	with.Asides = func(r *almanac.Recipe) []string { return []string{r.ID + ": " + said} }
	notes := func(p compendium.Pages, id string, from int) (out []string, of leaves.Leaf) {
		of, _ = p.Recipe(id, from)
		for _, b := range of.Tall {
			if n, is := b.(leaves.Note); is {
				out = append(out, n.Words)
			}
		}
		return out, of
	}
	_, short := notes(plain, "old", 0)
	_, long := notes(with, "old", 0)
	if long.Listing.Rows < short.Listing.Rows {
		t.Errorf("%d pages with it, %d without", long.Listing.Rows, short.Listing.Rows)
	}
	for from := range long.Listing.Rows {
		if got, _ := notes(with, "old", from); !slices.Equal(got, []string{compendium.AsHistory, "old: " + said}) {
			t.Errorf("page %d says %q", from, got)
		}
	}
	if got, _ := notes(plain, "cups", 0); len(got) != 0 {
		t.Errorf("without it a page says %q", got)
	}
}
