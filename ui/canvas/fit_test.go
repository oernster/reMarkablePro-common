package canvas

import (
	"image"
	"testing"
)

// A wide and a tall picture keep their shape inside their room.
func TestInside(t *testing.T) {
	t.Parallel()
	room := image.Pt(300, 200)
	for size, want := range map[image.Point]image.Point{
		image.Pt(1200, 400): image.Pt(300, 100), image.Pt(400, 1200): image.Pt(66, 200), image.Pt(30, 20): room,
		image.Pt(5000, 1): image.Pt(300, 1), image.Pt(1, 5000): image.Pt(1, 200), {}: {},
	} {
		if got := Inside(size, room); got != want {
			t.Errorf("%v sits as %v, want %v", size, got, want)
		}
	}
}
