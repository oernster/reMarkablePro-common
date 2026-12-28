package atlas_test

import (
	"slices"
	"testing"

	. "remarkablepro-common/application/atlas"
)

// Words that have room stay whole; longer ones end after a whole word with the sign.
func TestShortened(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		words string
		most  int
		want  string
	}{{"Quill pen", 9, "Quill pen"}, {"Quill pen, cut", 12, "Quill pen\u2026"}, {"Écritoire of brass", 11, "Écritoire\u2026"}} {
		if got := Shortened(c.words, c.most); got != c.want {
			t.Errorf("%q in %d is %q", c.words, c.most, got)
		}
	}
}

// Names in a row have commas and one "and", with no comma before it.
func TestInARow(t *testing.T) {
	t.Parallel()
	for want, of := range map[string][]string{"": nil, "a": {"a"}, "a and b": {"a", "b"}, "a, b and c": {"a", "b", "c"}} {
		if got := InARow(of); got != want {
			t.Errorf("%v is %q", of, got)
		}
	}
	if got := OneOf([]string{"a", "b", "c"}); got != "a, b or c" {
		t.Errorf("one of them is %q", got)
	}
}

// Two ways never have one name: the second goes by its other one. Each opens its own page.
func TestWays(t *testing.T) {
	t.Parallel()
	var seen []string
	see := func(what string) func() { return func() { seen = append(seen, what) } }
	var w Ways
	w = w.To("Brush", "The kind", see("kind")).To("Brush", "How it works", see("mechanism")).To("Brush", "How it works", see("none"))
	if got := w.Names(); !slices.Equal(got, []string{"Brush", "How it works"}) {
		t.Errorf("they are called %q", got)
	}
	for _, way := range w {
		way.See()
	}
	if !slices.Equal(seen, []string{"kind", "mechanism"}) {
		t.Errorf("they opened %q", seen)
	}
}
