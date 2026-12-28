package gallery

import "testing"

// FR-020: of the photographs a record names, those that are held are shown, each once.
func TestThoseThatAreHeld(t *testing.T) {
	t.Parallel()
	l := New([]Photograph{{ID: "a"}, {ID: "b"}})
	of := l.Held([]string{"b", "b", "none", "a"})
	if len(of) != 2 || of[0].ID != "b" || of[1].ID != "a" {
		t.Errorf("%d are held", len(of))
	}
}
