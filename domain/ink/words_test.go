package ink

import "testing"

// Words are typed or written, never both: what comes takes the place of what was
// there and nothing at all takes the place of nothing.
func TestWordsAreTypedOrWritten(t *testing.T) {
	t.Parallel()
	line := []Stroke{Drawn(Ballpoint, Black, []Point{{X: 1, Y: 1, W: 1}})}
	var none Words
	typed := none.Typing("a gem fair")
	written := typed.Written(line)
	if !none.Empty() || typed.Empty() || written.Empty() {
		t.Error("what is empty is told wrongly")
	}
	if written.Typed != "" || len(written.Strokes) != 1 {
		t.Errorf("ink over typing leaves %+v", written)
	}
	if w := typed.Written(nil); w.Typed != "a gem fair" {
		t.Errorf("no ink leaves %+v", w)
	}
	if w := written.Typing(""); len(w.Strokes) != 1 {
		t.Errorf("nothing typed leaves %+v", w)
	}
	if w := written.Typing("again"); len(w.Strokes) != 0 || w.Typed != "again" {
		t.Errorf("typing over ink leaves %+v", w)
	}
}
