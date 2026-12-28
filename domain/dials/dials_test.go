package dials

import (
	"maps"
	"testing"
)

var rack = Rack{"mass": {Least: 1, First: 400, Most: 1000, Per: 10}}

// A dial stays within its limits, whatever it is put at; what is not set stands as at the first start.
func TestADialKeepsItsLimits(t *testing.T) {
	t.Parallel()
	d := rack["mass"]
	if d.To(0) != 1 || d.To(2000) != 1000 || d.Has(0) || !d.Has(1000) {
		t.Error("a dial goes past its limits")
	}
	if d.In(25) != 2.5 || d.Of(2.46) != 25 {
		t.Errorf("25 steps are %v and 2.46 is %d of them", d.In(25), d.Of(2.46))
	}
	if rack.At(nil, "mass") != 400 || rack.At(Set{"mass": 0}, "mass") != 400 || rack.In(Set{"mass": 5}, "mass") != .5 {
		t.Error("a dial does not stand where it was put")
	}
}

// Setting a dial leaves the set it was in as it was; what the rack does not have is let go.
func TestASetIsNeverChanged(t *testing.T) {
	t.Parallel()
	first := rack.With(nil, "mass", 5000)
	next := rack.With(first, "mass", 7)
	if first["mass"] != 1000 || next["mass"] != 7 || len(next.Without("mass")) != 0 || next["mass"] != 7 {
		t.Errorf("%v became %v", first, next)
	}
	if kept := rack.Mended(Set{"mass": 9, "old": 1}); !maps.Equal(kept, Set{"mass": 9}) {
		t.Errorf("%v is kept", kept)
	}
	if kept := rack.Mended(Set{"mass": 0}); len(kept) != 0 {
		t.Errorf("%v is kept", kept)
	}
}
