package keyed

import (
	"slices"
	"testing"
)

// A name chosen twice is chosen no more; which was chosen first makes no difference.
func TestNames(t *testing.T) {
	t.Parallel()
	var n Names
	if n.All() != nil || n.Has("") {
		t.Errorf("no names are %q", n.All())
	}
	n = n.Turned("The Met").Turned("Rijksmuseum")
	if n != Names("").Turned("Rijksmuseum").Turned("The Met") || !slices.Equal(n.All(), []string{"Rijksmuseum", "The Met"}) || !n.Has("The Met") {
		t.Errorf("two names are %q", n.All())
	}
	if n = n.Turned("The Met"); n.Has("The Met") || !n.Has("Rijksmuseum") {
		t.Errorf("one taken out leaves %q", n.All())
	}
	if n = n.Turned("Rijksmuseum"); n != "" {
		t.Errorf("both taken out leave %q", n)
	}
}
