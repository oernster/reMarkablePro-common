package deskkit

import (
	"fmt"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/gameroom/shots"
)

// workers share the pages of each layout, every one with painters of its own.
const workers = 4

// EveryPage draws every shot in both layouts and holds that it fits and looks as it did.
func EveryPage[D any, P shots.Painter[D]](t *testing.T, painters func() gameroom.Both[P], all func() []shots.Shot[D]) {
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		for w := range workers {
			t.Run(fmt.Sprintf("%s-%d", l, w), func(t *testing.T) {
				t.Parallel()
				p := painters().For(l)
				for i, s := range all() {
					if i%workers == w {
						name := s.Name + "-" + string(l)
						d := s.Draw(p)
						Fits(t, name, d)
						testkit.Golden(t, name, Less(d.Frame))
					}
				}
			})
		}
	}
}

// Fits holds that no word of a page was cut and that every place on it is large enough to tap, on the page and
// apart from the others.
func Fits(t testkit.T, name string, d gameroom.Drawn) {
	t.Helper()
	for _, c := range d.Cut {
		t.Errorf("%s cuts %q", name, c)
	}
	for i, a := range d.Spots {
		if a.Box.Dx() < gamepage.Target || a.Box.Dy() < gamepage.Target {
			t.Errorf("%s: %v of %v is too small to tap", name, a.Box, a.Act)
		}
		if !a.Box.In(d.Frame.Rect) {
			t.Errorf("%s: %v of %v is off the page", name, a.Box, a.Act)
		}
		for _, b := range d.Spots[i+1:] {
			if a.Box.Overlaps(b.Box) {
				t.Errorf("%s: %v of %v is under %v of %v", name, a.Box, a.Act, b.Box, b.Act)
			}
		}
	}
}

// Less is a frame at a fifth of its size, each pixel the mean of those it stands for: a golden of a photograph
// weighs megabytes otherwise.
func Less(f *image.RGBA) *image.RGBA {
	const by, channels = 5, 4
	out := image.NewRGBA(image.Rect(0, 0, f.Rect.Dx()/by, f.Rect.Dy()/by))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			for c := range channels {
				sum := 0
				for dy := range by {
					for dx := range by {
						sum += int(f.Pix[f.PixOffset(x*by+dx, y*by+dy)+c])
					}
				}
				out.Pix[out.PixOffset(x, y)+c] = uint8(sum / (by * by))
			}
		}
	}
	return out
}
