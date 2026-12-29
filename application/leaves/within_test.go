package leaves_test

import (
	"slices"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/sample"
)

// told is the sample book with things that are told of in words.
type told struct{ sample.Book }

func (told) FindTitle() string { return "Find anything told" }

func (told) Entries(of leaves.Subject) []leaves.Entry {
	if of != sample.Things {
		return nil
	}
	return []leaves.Entry{
		{Name: "Bog", Under: "Land", Within: []string{"A bog holds peat."}}, {Name: "Peat", Under: "Fuel", Within: []string{"Peat burns."}}, {Name: "Moor", Within: []string{"Its peat is deep."}}, {Name: "Echo", Under: "Sound", Within: []string{"It is repeated."}},
	}
}

// A thing is found by its name first, then by what is told of it, which its row says; the middle of a word finds
// nothing.
func TestFindLooksWithin(t *testing.T) {
	t.Parallel()
	found := leafkit.Desk(told{}, &testkit.Kept[dials.Set]{}).Find("peat").Rows
	want := []atlas.Listed{{At: 1, Name: "Peat", Under: "Fuel"}, {At: 0, Name: "Bog", Under: "Land; " + atlas.InItsWords}, {At: 2, Name: "Moor", Under: atlas.InItsWords}}
	if !slices.Equal(found, want) {
		t.Errorf("found %+v", found)
	}
}

// A book's own name for Find stands over the search; one that gives none leaves the shared one.
func TestFindIsNamedByTheBook(t *testing.T) {
	t.Parallel()
	for name, book := range map[string]leaves.Book{"Find anything told": told{}, "": sample.Book{}} {
		if got := leafkit.Desk(book, &testkit.Kept[dials.Set]{}).Find("thing").Title; got != name {
			t.Errorf("%T calls it %q, not %q", book, got, name)
		}
	}
}

// A name begins with a large letter whatever its first one is.
func TestCapital(t *testing.T) {
	t.Parallel()
	for of, want := range map[string]string{"": "", "éclair": "Éclair", "walnut": "Walnut", "½ egg": "½ egg"} {
		if got := leaves.Capital(of); got != want {
			t.Errorf("%q begins as %q", of, got)
		}
	}
}
