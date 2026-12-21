package screens

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// Menus of every size an app uses: Close and Back alone; or with one more.
var menuSizes = []int{2, 3}

func layouts(menuButtons int) map[surface.Layout]Geometry {
	return map[surface.Layout]Geometry{
		surface.Landscape: For(surface.Landscape, menuButtons),
		surface.Portrait:  For(surface.Portrait, menuButtons),
	}
}

// apart reports every pair of rectangles that overlap or leave the frame.
func apart(t *testing.T, l surface.Layout, g Geometry, rs map[string]image.Rectangle) {
	t.Helper()
	frame := image.Rect(0, 0, g.Width, g.Height)
	for a, r := range rs {
		if !r.In(frame) || r.Empty() {
			t.Errorf("%s: %s %v is empty or leaves the %v frame", l, a, r, frame)
		}
		for b, s := range rs {
			if a < b && r.Overlaps(s) {
				t.Errorf("%s: %s %v overlaps %s %v", l, a, r, b, s)
			}
		}
	}
}

func named(rs []image.Rectangle) map[string]image.Rectangle {
	out := map[string]image.Rectangle{}
	for i, r := range rs {
		out[string(rune('a'+i))] = r
	}
	return out
}

func TestMenuAndStoryButtonsFitWithoutOverlapping(t *testing.T) {
	t.Parallel()
	for _, n := range menuSizes {
		for l, g := range layouts(n) {
			if len(g.Menu) != n {
				t.Fatalf("%s: %d menu buttons, want %d", l, len(g.Menu), n)
			}
			apart(t, l, g, named(g.Menu))
			apart(t, l, g, map[string]image.Rectangle{
				"body": g.StoryBody, "back": g.StoryBack, "previous": g.StoryPrev, "next": g.StoryNext, "count": g.StoryPageCount,
			})
		}
	}
}

func TestChoiceButtonsFitWithoutOverlapping(t *testing.T) {
	t.Parallel()
	for l, g := range layouts(menuSizes[0]) {
		// The large grid full, the dense grid full and a list longer than it.
		for _, n := range []int{ChoiceSlots, DenseSlots, DenseSlots + 1} {
			bs := g.ChoiceButtons(n)
			if want := Shown(n) + 1; len(bs) != want {
				t.Fatalf("%s: %d buttons for %d choices, want %d", l, len(bs), n, want)
			}
			apart(t, l, g, named(bs))
			if back := bs[len(bs)-1]; back.Max.Y+NoteDrop >= g.Height {
				t.Errorf("%s: a note beneath Back of %d choices leaves the frame", l, n)
			}
		}
	}
	if ChoiceDensePx < NotePx {
		t.Errorf("dense labels of %d px are under the reading size of %d px", ChoiceDensePx, NotePx)
	}
}

// The tablet turns one fixed surface; each layout is that surface one way
// round, which is what lets a turn swap between them.
func TestTheLayoutsAreOneSurfaceTurned(t *testing.T) {
	t.Parallel()
	ls := layouts(menuSizes[0])
	for l, g := range ls {
		if g.Layout != l {
			t.Errorf("the %s geometry names %s", l, g.Layout)
		}
	}
	p, w := ls[surface.Portrait], ls[surface.Landscape]
	if p.Width != w.Height || p.Height != w.Width {
		t.Error("portrait must be landscape's surface turned a quarter")
	}
}
