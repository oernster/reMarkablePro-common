package atlas

import (
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/ui/writing"
)

// stripped draws the shared pad with a strip of an app's own over its paper.
type stripped struct {
	*writing.Painter
	draw func(part *image.RGBA) *Sheet
	// spots is what of the strip answers a tap, as it was last drawn; cut the words with no room.
	spots []writing.Spot
	cut   []string
}

// Stripped is a pad with a strip over its paper, which draw draws on a part of the frame each time
// the pad draws that part again.
func Stripped(pad *writing.Painter, draw func(part *image.RGBA) *Sheet) writing.Drawer {
	return &stripped{Painter: pad, draw: draw}
}

// Page and Part draw what the shared pad does, with the strip where that is on it.
func (t *stripped) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	return t.with(t.Painter.Page(n, l), image.Rect(0, 0, t.Geometry().Width, t.Geometry().Height))
}

func (t *stripped) Part(frame *image.RGBA, n *notebook.Notebook, l writing.Look, part image.Rectangle) writing.Drawn {
	return t.with(t.Painter.Part(frame, n, l, part), part)
}

func (t *stripped) with(d writing.Drawn, part image.Rectangle) writing.Drawn {
	if part = part.Intersect(t.Geometry().Strip); !part.Empty() {
		s := t.draw(d.Frame.SubImage(part).(*image.RGBA))
		t.spots, t.cut = nil, s.Cut
		for _, at := range s.Spots {
			t.spots = append(t.spots, writing.Spot{Box: at.Box, Act: writing.Act(at.Act), At: at.At})
		}
	}
	d.Spots, d.Cut = append(d.Spots, t.spots...), append(d.Cut, t.cut...)
	return d
}
