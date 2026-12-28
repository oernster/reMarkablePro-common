package atlaskit

import (
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
)

// Letters answers a check that the fonts have every letter of some words, so that none is drawn as a
// box. It has seen one no font has: strange must hold such a letter.
func Letters(t *testing.T, strange string) func(who string, words ...string) {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := atlas.Has(fonts)
	lacks := func(words string) bool { return strings.ContainsFunc(words, func(r rune) bool { return !has(r) }) }
	if !lacks(strange) {
		t.Error("a letter no font has goes unseen")
	}
	return func(who string, words ...string) {
		t.Helper()
		for _, w := range words {
			if lacks(w) {
				t.Errorf("%s: %q cannot be drawn", who, w)
			}
		}
	}
}
