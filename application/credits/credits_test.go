package credits

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/cited"
)

const ofWiki, free = "CC BY-SA 4.0", "CC BY 4.0"

var (
	brie  = cited.Source{Name: "Wikipedia: Brie", Address: "https://en.wikipedia.org/w/index.php?oldid=7", Licence: ofWiki, Revision: 7}
	edam  = cited.Source{Name: "Wikipedia: Edam", Address: "https://en.wikipedia.org/w/index.php?oldid=8", Licence: ofWiki, Revision: 8}
	paper = cited.Source{Name: "A paper.", Address: "https://pmc.ncbi.nlm.nih.gov/articles/PMC12/", Licence: free}
	book  = cited.Source{Name: "A handbook", Address: "https://example.com/book", Licence: free}
)

func from(of ...cited.Source) (out []cited.Words) {
	for _, s := range of {
		out = append(out, cited.Words{From: s})
	}
	return out
}

func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %q, want %q", what, got, want)
	}
}

// Each source is named once, those of one licence together.
func TestTheLineOfAPage(t *testing.T) {
	t.Parallel()
	same(t, "two articles", Line(from(brie, edam)), Wikipedia)
	same(t, "all of them", Line(from(brie, paper, edam, book)), "Wikipedia, CC BY-SA 4.0; PMC12, A handbook, CC BY 4.0")
	same(t, "none", Line(nil), "")
}

func TestASourceUnderItsWords(t *testing.T) {
	t.Parallel()
	same(t, "an article", Source(brie, "paper"), "From the article Brie, Wikipedia.")
	same(t, "a paper", Source(paper, "paper"), "From the paper A paper.")
	same(t, "a book", Source(book, "book"), "From the book A handbook.")
}

func TestTheCreditOfAPicture(t *testing.T) {
	t.Parallel()
	same(t, "a photograph", Picture("Photograph", &cited.Picture{Maker: "Somebody", Licence: "CC0"}), "Photograph: Somebody, CC0.")
}

// About these figures names each article with its revision in one passage, then the others.
func TestTheSourcesOfASubject(t *testing.T) {
	t.Parallel()
	want := []string{
		"Words from Wikipedia, CC BY-SA 4.0, each article with the revision read: Brie (7); Edam (8).",
		"A paper, CC BY 4.0, https://pmc.ncbi.nlm.nih.gov/articles/PMC12/",
	}
	if got := Sources(from(brie, paper, edam)); !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if got := Sources(from(paper)); !slices.Equal(got, want[1:]) {
		t.Errorf("with no article: %q", got)
	}
}
