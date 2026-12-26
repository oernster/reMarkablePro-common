package news

import (
	"slices"
	"testing"
	"time"
)

var breakfast = time.Date(2026, 12, 26, 6, 54, 0, 0, time.UTC)

func titlesOf(items []Headline) []string {
	out := make([]string, len(items))
	for i, h := range items {
		out[i] = h.Title
	}
	return out
}

// A feed was measured giving one story twice: two addresses and two titles
// over one description. The newer is kept and the next story takes the place
// the other had, so the limit is still filled.
func TestNewestFirstTellsEachStoryOnce(t *testing.T) {
	t.Parallel()
	in := []Headline{
		{Title: "Storm latest: roads shut", Description: "Eleven villages cut off by snow", Link: "https://example.com/1", Published: breakfast.Add(-9 * time.Minute)},
		{Title: "Storm latest: villages cut off", Description: "Eleven  villages cut off by Snow ", Link: "https://example.com/2", Published: breakfast},
		{Title: "Museum opens", Description: "After ten years", Link: "https://example.com/3", Published: breakfast.Add(-time.Hour)},
	}
	if got, want := titlesOf(NewestFirst(in, 2)), []string{"Storm latest: villages cut off", "Museum opens"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWhatCountsAsARepeat(t *testing.T) {
	t.Parallel()
	first := Headline{Title: "Crabs on the march", Description: "A scientist counts them", Link: "https://example.com/a", Published: breakfast}
	cases := []struct {
		name string
		next Headline
		want bool
	}{
		{"the same address", Headline{Title: "x", Description: "y", Link: " https://example.com/a "}, true},
		{"the same description", Headline{Title: "x", Description: "a scientist  counts THEM", Link: "https://example.com/b"}, true},
		{"the same title hours earlier", Headline{Title: "Crabs on the March", Description: "y", Link: "https://example.com/b", Published: breakfast.Add(-11 * time.Hour)}, true},
		{"the same title hours later", Headline{Title: "Crabs on the march", Description: "y", Link: "https://example.com/b", Published: breakfast.Add(11 * time.Hour)}, true},
		// A programme's episodes share its name and come days apart.
		{"the same title another day", Headline{Title: "Crabs on the march", Description: "y", Link: "https://example.com/b", Published: breakfast.Add(-7 * 24 * time.Hour)}, false},
		{"nothing in common", Headline{Title: "x", Description: "y", Link: "https://example.com/b", Published: breakfast}, false},
	}
	for _, c := range cases {
		if got := len(NewestFirst([]Headline{first, c.next}, 2)) == 1; got != c.want {
			t.Errorf("%s: repeat %v, want %v", c.name, got, c.want)
		}
	}
}

// What a feed left out never makes two stories one.
func TestMissingWordsAreNotARepeat(t *testing.T) {
	t.Parallel()
	in := []Headline{{Title: "a", Published: breakfast}, {Title: "b", Published: breakfast}, {Link: "https://example.com/c", Published: breakfast}, {Link: "https://example.com/d", Published: breakfast}}
	if got := NewestFirst(in, len(in)); len(got) != len(in) {
		t.Errorf("kept %d of %d: %+v", len(got), len(in), got)
	}
}
