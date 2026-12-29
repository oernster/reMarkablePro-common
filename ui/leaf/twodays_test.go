package leaf_test

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/sample"
	"remarkablepro-common/ui/leaf"
)

// paired is the sample with a second thing of the day.
type paired struct{ sample.Book }

func (paired) Front() leaves.Front {
	of := sample.Book{}.Front()
	of.Second = leaves.Day{Heading: "Another of the day", Name: "Thing 9", Under: "one of thirty", Words: []string{"It is told of too."}, Picture: sample.Shot, Link: leaves.At(sample.Things, sample.Thing, "9")}
	return of
}

// The two things of the day stand in boxes of one size and each leads to its own page.
func TestTwoThingsOfTheDay(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		t.Run(string(l), func(t *testing.T) {
			t.Parallel()
			d := leafkit.Desk(paired{}, &testkit.Kept[dials.Set]{})
			drawn := leaf.Shown(d, painter(t, l), "")
			if len(drawn.Cut) > 0 {
				t.Errorf("cut: %q", drawn.Cut)
			}
			boxes := map[string]image.Rectangle{}
			for _, s := range drawn.Spots {
				if s.Act == leaf.Does {
					if act := drawn.Acts[s.At](s.Box.Min); act.Link.View == sample.Thing {
						boxes[act.Link.ID] = s.Box
					}
				}
			}
			if len(boxes) != 2 || boxes["7"].Size() != boxes["9"].Size() || boxes["7"].Overlaps(boxes["9"]) {
				t.Errorf("the boxes of the days are %v", boxes)
			}
			testkit.Golden(t, "two-days-"+string(l), drawn.Frame)
		})
	}
}

// credited is a page with a credit of two lines and a button, kept Clear or not.
type credited struct {
	sample.Book
	clear bool
}

func (c credited) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	upward := leaves.Draw{Low: 300, What: func(leaves.Room) []leaves.Mark {
		return []leaves.Mark{leaves.Text{Words: "Standing", X: 60, Y: 260, Px: 40, Up: true}}
	}}
	of := []leaves.Block{upward}
	return leaves.Leaf{Title: "Credited", Clear: c.clear, Credit: strings.Repeat("Somebody made this. ", 7), Wide: []leaves.Column{{Share: 1, Blocks: of}}, Tall: of,
		Foot: []leaves.Button{{Label: "Things", Act: leaves.To(leaves.At(sample.Things, "", ""))}}}, true
}

// The buttons over a credit of two lines stand higher on a tall page that asks for it and nowhere else.
func TestTheCreditIsClearOfTheButtons(t *testing.T) {
	t.Parallel()
	foot := func(l surface.Layout, clear bool) (y int) {
		d := leafkit.Desk(credited{clear: clear}, &testkit.Kept[dials.Set]{})
		d.ShowTile(0)
		drawn := leaf.Shown(d, painter(t, l), "")
		for _, s := range drawn.Spots {
			if s.Act == leaf.Does {
				y = max(y, s.Box.Min.Y)
			}
		}
		return y
	}
	if with, without := foot(surface.Portrait, true), foot(surface.Portrait, false); with >= without || without == 0 {
		t.Errorf("tall: at %d when clear, at %d when not", with, without)
	}
	if with, without := foot(surface.Landscape, true), foot(surface.Landscape, false); with != without || without == 0 {
		t.Errorf("wide: at %d when clear, at %d when not", with, without)
	}
}
