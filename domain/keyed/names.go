package keyed

import (
	"slices"
	"strings"
)

// Names are some names, each once, in the order of the letters. They can be compared, so that
// a page that holds them can.
type Names string

// between parts one name from the next: no name has it.
const between = "\n"

// All are the names.
func (n Names) All() []string {
	if n == "" {
		return nil
	}
	return strings.Split(string(n), between)
}

// Has says that a name is among them; none is where there are none.
func (n Names) Has(name string) bool { return slices.Contains(n.All(), name) }

// Turned is n with a name more; without it where it was there.
func (n Names) Turned(name string) Names {
	all := n.All()
	if at, there := slices.BinarySearch(all, name); there {
		all = slices.Delete(all, at, at+1)
	} else {
		all = slices.Insert(all, at, name)
	}
	return Names(strings.Join(all, between))
}
