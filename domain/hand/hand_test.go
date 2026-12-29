package hand

import "testing"

// Every letter has its strokes, one after another; one the hand does not have fails loudly, so that no
// picture is short of one.
func TestTheHand(t *testing.T) {
	t.Parallel()
	for r, l := range letters {
		lines, wide := Lines(string(r))
		if len(lines) != len(l.strokes) || wide != l.wide {
			t.Errorf("%q has %d strokes of %d and is %v wide", r, len(lines), len(l.strokes), wide)
		}
	}
	if two, wide := Lines("nn"); two[1][0][0] != two[0][0][0]+wide/2 {
		t.Error("the second letter does not follow the first")
	}
	defer func() {
		if recover() == nil {
			t.Error("a letter was left out without a word")
		}
	}()
	Lines("\u00df")
}
