package molecules

import "testing"

// An atom is found by its number.
func TestAnAtom(t *testing.T) {
	t.Parallel()
	m := Molecule{Atoms: []Atom{{N: 3, Sign: "N"}}}
	if a := m.Atom(3); a == nil || a.Sign != "N" || m.Atom(1) != nil {
		t.Errorf("the third atom is %v", a)
	}
}
