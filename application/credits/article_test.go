package credits

import (
	"testing"

	"remarkablepro-common/domain/cited"
)

// The article read is the one about the thing itself, not the first that has a word on it.
func TestTheArticleAboutAThing(t *testing.T) {
	t.Parallel()
	stilton := cited.Source{Name: "Wikipedia: Blue Stilton", Revision: 9}
	same(t, "the one that names it", Article("Stilton (blue)", from(paper, brie, stilton, edam)), "Blue Stilton")
	same(t, "the first where none does", Article("Whey", from(edam, brie)), "Edam")
	same(t, "none", Article("Whey", from(paper, book)), "")
}
