package surface

import (
	"image"
	"testing"
)

func TestADragIsAsLongAsItsStraightLine(t *testing.T) {
	t.Parallel()
	d := Drag{From: image.Pt(10, 50), To: image.Pt(40, 10)}
	if d.By() != image.Pt(30, -40) || !d.AtLeast(50) || d.AtLeast(51) {
		t.Errorf("%v moved by %v", d, d.By())
	}
}
