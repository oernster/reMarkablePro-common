package cutaway

import (
	"testing"

	"remarkablepro-common/domain/outlines"
)

// A line that stays ends in no arrow; the box of a drawing holds its surfaces and its lines, unless it has a frame
// of its own.
func TestADrawing(t *testing.T) {
	t.Parallel()
	if Wire.Moves() || Thin.Moves() || !Style("steam").Moves() {
		t.Error("the wrong lines move")
	}
	s := Stage{
		Surfaces: []Surface{{Shapes: []outlines.Shape{{Outline: []outlines.Point{{2, 3}, {6, 3}, {6, 5}}}}}},
		Lines:    []Line{{Points: []outlines.Point{{1, 4}, {4, 9}}}},
	}
	if got := s.Box(); got != [4]float64{1, 3, 6, 9} {
		t.Errorf("%v", got)
	}
	if s.Frame = [4]float64{0, 0, 9, 9}; s.Box() != s.Frame {
		t.Errorf("a drawing with a frame takes %v", s.Box())
	}
	if got := (Stage{}).Box(); got != [4]float64{} {
		t.Errorf("an empty drawing takes %v", got)
	}
}
