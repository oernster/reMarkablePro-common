package gameloop

import (
	"image"
	"testing"
)

func TestWhereFramesDiffer(t *testing.T) {
	t.Parallel()
	was, is := image.NewRGBA(image.Rect(0, 0, 200, 200)), image.NewRGBA(image.Rect(0, 0, 200, 200))
	if got := changed(was, is); got != nil {
		t.Errorf("two that are the same differ at %v", got)
	}
	for _, p := range []image.Point{{0, 0}, {5, 3}, {199, 100}, {30, 101}} {
		is.Pix[is.PixOffset(p.X, p.Y)+2] = 1
	}
	got := changed(was, is)
	if len(got) != 2 || got[0] != image.Rect(0, 0, 6, 4) || got[1] != image.Rect(30, 100, 200, 102) {
		t.Errorf("they differ at %v", got)
	}
	turn(is)
	if is.Pix[is.PixOffset(199, 199)+2] != 1 || opposite(image.Pt(0, 0), is.Rect.Max) != image.Pt(199, 199) {
		t.Error("a frame was not turned")
	}
}
