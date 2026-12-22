package choice

import (
	"slices"
	"testing"
)

var names = []string{"Alpha", "Beta", "Gamma", "Delta"}

// A tap turns a name off, a second turns it on; the last one on cannot be
// turned off.
func TestANameTurnsOffAndOnButTheLastStaysOn(t *testing.T) {
	t.Parallel()
	off, refused := Toggle(names, nil, "Gamma")
	if refused || !slices.Equal(off, []string{"Gamma"}) {
		t.Fatalf("turning Gamma off gave %v, refused %v", off, refused)
	}
	off, _ = Toggle(names, off, "Alpha")
	if !slices.Equal(off, []string{"Alpha", "Gamma"}) {
		t.Errorf("the choice is not kept in the list's order: %v", off)
	}
	on, refused := Toggle(names, off, "Gamma")
	if refused || !slices.Equal(on, []string{"Alpha"}) {
		t.Errorf("turning Gamma on gave %v, refused %v", on, refused)
	}
	if none, _ := Toggle(names, on, "Alpha"); none != nil {
		t.Errorf("everything on is %#v, want none", none)
	}
	if !slices.Equal(off, []string{"Alpha", "Gamma"}) {
		t.Errorf("turning on changed the choice it was given: %v", off)
	}
	last := []string{"Alpha", "Beta", "Gamma"}
	if got, refused := Toggle(names, last, "Delta"); !refused || !slices.Equal(got, last) {
		t.Errorf("turning off the last gave %v, refused %v", got, refused)
	}
	if got := On(names, last); !slices.Equal(got, []bool{false, false, false, true}) {
		t.Errorf("on %v", got)
	}
}

// A saved choice the list cannot use is dropped and said.
func TestASavedChoiceThatCannotBeUsedIsDropped(t *testing.T) {
	t.Parallel()
	off, ignored := Usable(names, []string{"Gamma", "Epsilon", "Alpha", "Gamma"})
	if !slices.Equal(off, []string{"Alpha", "Gamma"}) || !slices.Equal(ignored, []string{"Epsilon", "Gamma"}) {
		t.Errorf("off %v, ignored %v", off, ignored)
	}
	all := []string{"Delta", "Gamma", "Beta", "Alpha"}
	if off, ignored := Usable(names, all); off != nil || !slices.Equal(ignored, all) {
		t.Errorf("everything off gave off %v, ignored %v", off, ignored)
	}
	if off, ignored := Usable(names, nil); off != nil || ignored != nil {
		t.Errorf("nothing saved gave off %v, ignored %v", off, ignored)
	}
	if off, _ := Usable(nil, []string{"Alpha"}); off != nil {
		t.Errorf("with no names at all: %v", off)
	}
}
