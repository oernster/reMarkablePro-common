// Package molecules is molecules laid out flat, as their sources lay them out.
package molecules

import (
	"slices"

	"remarkablepro-common/domain/cited"
)

// Atom is one of a molecule's by its number, with where it stands; Bond joins two of them.
type Atom struct {
	N    int
	Sign string
	X, Y float64
}

type Bond struct{ From, To, Order int }

// Molecule is one as its source lays it out.
type Molecule struct {
	ID, Name, Formula string
	Atoms             []Atom
	Bonds             []Bond
	From              cited.Source
}

// Atom is that of a number; nil for none.
func (m *Molecule) Atom(n int) *Atom {
	if i := slices.IndexFunc(m.Atoms, func(a Atom) bool { return a.N == n }); i >= 0 {
		return &m.Atoms[i]
	}
	return nil
}
