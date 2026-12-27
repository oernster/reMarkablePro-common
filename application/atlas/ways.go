package atlas

import "slices"

// Way is a page another leads to, with what opens it.
type Way struct {
	Name string
	See  func()
}

// Ways are those a page leads to, no two under one name.
type Ways []Way

// To is w with one way more. Where another has its name already it goes by other; one that has
// both names there leads nowhere new and is left out.
func (w Ways) To(name, other string, see func()) Ways {
	names := w.Names()
	if slices.Contains(names, name) {
		name = other
	}
	if slices.Contains(names, name) {
		return w
	}
	return append(w, Way{name, see})
}

// Names are what they are called, in their order.
func (w Ways) Names() (names []string) {
	for _, way := range w {
		names = append(names, way.Name)
	}
	return names
}
