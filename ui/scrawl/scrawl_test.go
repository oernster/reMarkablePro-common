package scrawl

import (
	"testing"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/testkit"
)

// A letter leaves ink; one the hand does not have fails loudly, so that no
// picture is short of one.
func TestTheHand(t *testing.T) {
	t.Parallel()
	n := notebook.NewKit(nil, func(notebook.Tools) {}, &testkit.Log{}).Jot(nil)
	for r, l := range letters {
		before := len(n.Page().Layer().Strokes)
		Says(n, string(r), 100, 300)
		if got := len(n.Page().Layer().Strokes) - before; got != len(l.strokes) {
			t.Errorf("%q leaves %d strokes of %d", r, got, len(l.strokes))
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a letter was left out without a word")
		}
	}()
	Says(n, "\u00df", 100, 300)
}
