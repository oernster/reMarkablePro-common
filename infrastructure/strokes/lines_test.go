package strokes

import (
	"testing"

	"remarkablepro-common/domain/ink"
)

// A stroke is drawn through its own points as thick as it was on the whole; a dot is there too.
func TestStrokesAsLinesOfAWebPage(t *testing.T) {
	t.Parallel()
	got := Lines([]ink.Stroke{
		ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 2, W: 3}, {X: 4.25, Y: 5, W: 5}}),
		ink.Drawn(ink.Shader, ink.Red, []ink.Point{{X: 7, Y: 8, W: 20}}),
	})
	want := []Line{{Path: "M1.0 2.0L4.2 5.0", Width: "4.0", Hue: ink.Black}, {Path: "M7.0 8.0Z", Width: "20.0", Hue: ink.Red, Clear: true}}
	if len(got) != len(want) {
		t.Fatalf("%d lines", len(got))
	}
	for i, l := range got {
		if l != want[i] {
			t.Errorf("line %d is %+v, not %+v", i, l, want[i])
		}
	}
}
