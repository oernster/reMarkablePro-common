package atlas_test

import (
	"testing"

	. "remarkablepro-common/application/atlas"
)

// What nothing here is called is offered to Wikipedia under its name; what was found and an empty
// box are not.
func TestAskingWikipedia(t *testing.T) {
	t.Parallel()
	says := func(title string) string { return "asked for " + title }
	none := Search{Typed: " élan vital "}.Told().Asking(says)
	same(t, "the title", none.Ask, "Élan vital")
	same(t, "how it goes", none.Says, "asked for Élan vital")
	same(t, "what is said", none.None, "Nothing here is called élan vital. Fewer letters find more; accents do not matter.")
	for what, s := range map[string]Search{"nothing typed": {}, "something found": {Typed: "ve", Rows: []Listed{{Name: "Venus"}}}} {
		if got := s.Told().Asking(says); got.Ask != "" || got.Says != "" || got.None != "" {
			t.Errorf("%s: %+v", what, got)
		}
	}
}
