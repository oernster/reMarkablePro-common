package atlas_test

import (
	"testing"

	. "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit/small"
)

// worded is a topic with three things that are told of in words; nothing else of it is asked for.
type worded struct{ Topic[small.Page] }

func (worded) Mend(*small.Page) {}

func (worded) Entries() []Findable[small.Page] {
	return []Findable[small.Page]{
		{Name: "Venus", Under: "Planet", Within: []string{"It is hidden by cloud."}}, {Name: "Cloud", Under: "Weather", Within: []string{"A cloud is water."}}, {Name: "Rain", Within: []string{"It falls from cloud."}},
	}
}

// What is told of a thing is looked in after every name; the row says so, with or without a line of its own. A thing
// found by its name comes once; the others come in the order of their words.
func TestFindLooksInWhatIsTold(t *testing.T) {
	t.Parallel()
	var now small.Page
	d := Open(Seam[small.Subject, small.Page]{
		Page: &now, Subjects: []small.Subject{small.Planets}, Topic: func(small.Subject) Topic[small.Page] { return worded{} },
	}, &testkit.Kept[State[small.Page]]{}, &testkit.Notebooks[string]{}, &testkit.Log{})
	same(t, "a word told", listed(d.Find("cloud").Rows), "Cloud, Weather; Rain, "+InItsWords+"; Venus, Planet; "+InItsWords)
	same(t, "the middle of a word", len(d.Find("loud").Rows), 0)
}
