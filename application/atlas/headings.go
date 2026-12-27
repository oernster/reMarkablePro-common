package atlas

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/domain/keyed"
)

// Heading is one of those that things are chosen under.
type Heading[T any] struct {
	// Value is what a thing has under it, an ID or a name; one that is empty is no choice.
	Value func(*T) string
	// Called is a value on its button, Within one in a sentence; nil for the value itself and for
	// what it is called.
	Called, Within func(value string) string
	// Order sorts the choices; nil leaves each where the first thing with it stands.
	Order func(a, b Valued) int
	// Many is what the choices are called where they are counted, such as "museums".
	Many string
}

// Valued is a value that some things have, with how many they are.
type Valued struct {
	Value string
	Count int
}

// MostFirst orders choices by how many things have them, those of as many by their names.
func MostFirst(a, b Valued) int {
	return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Value, b.Value))
}

// Headings are all that a list is chosen by. What is chosen is the values taken under each, in
// the order of the headings.
type Headings[T any] []Heading[T]

// Fits reports whether a thing is of what is chosen: under one heading any of the values will do,
// each heading with one has to fit.
func (h Headings[T]) Fits(thing *T, chosen []keyed.Names) bool {
	for i, names := range chosen {
		if names != "" && !names.Has(h[i].Value(thing)) {
			return false
		}
	}
	return true
}

// Choices are the values that some of the things have.
func (h Heading[T]) Choices(of []T) []Valued {
	var all []Valued
	place := map[string]int{}
	for i := range of {
		v := h.Value(&of[i])
		if v == "" {
			continue
		}
		if _, there := place[v]; !there {
			place[v], all = len(all), append(all, Valued{Value: v})
		}
		all[place[v]].Count++
	}
	if h.Order != nil {
		slices.SortStableFunc(all, h.Order)
	}
	return all
}

func (h Heading[T]) called(value string) string {
	if h.Called == nil {
		return value
	}
	return h.Called(value)
}

func (h Heading[T]) within(value string) string {
	if h.Within == nil {
		return h.called(value)
	}
	return h.Within(value)
}

// Options are the choices under each heading; At is the place of one among those of its own.
func (h Headings[T]) Options(of []T, chosen []keyed.Names) [][]Option {
	out := make([][]Option, len(h))
	for i := range h {
		for at, v := range h[i].Choices(of) {
			out[i] = append(out[i], Option{Name: h[i].called(v.Value), Count: v.Count, On: chosen[i].Has(v.Value), At: at})
		}
	}
	return out
}

// Mended is what is chosen without the values that nothing has.
func (h Headings[T]) Mended(of []T, chosen []keyed.Names) []keyed.Names {
	out := make([]keyed.Names, len(h))
	for i := range h {
		for _, v := range h[i].Choices(of) {
			if chosen[i].Has(v.Value) {
				out[i] = out[i].Turned(v.Value)
			}
		}
	}
	return out
}

// InWords says what is chosen, more than two under one heading by their number; empty for no
// choice.
func (h Headings[T]) InWords(of []T, chosen []keyed.Names) string {
	const most = 2
	var parts []string
	for i := range h {
		var names []string
		for _, v := range h[i].Choices(of) {
			if chosen[i].Has(v.Value) {
				names = append(names, h[i].within(v.Value))
			}
		}
		switch {
		case len(names) > most:
			parts = append(parts, "any of "+Count(len(names))+" "+h[i].Many)
		case len(names) > 0:
			parts = append(parts, strings.Join(names, " or "))
		}
	}
	return strings.Join(parts, "; ")
}
