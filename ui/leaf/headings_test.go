package leaf_test

import (
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/sample"
	"remarkablepro-common/ui/leaf"
)

// parts is a page of steps with a short and a long heading among them, beside others in a narrow column.
type parts struct{ sample.Book }

func (parts) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	of := []leaves.Block{leaves.Bar{Title: "How"}, leaves.Steps{First: 3, Steps: []string{"Grind the nib.", "[The dough]", "Stir it.", "[Sufficient for Two Large or for Three Small Bottles of the Finest Ink]", "Pour it out and leave it alone until it is needed."}}}
	return leaves.Leaf{Title: "Parts", Wide: []leaves.Column{{Share: 1, Blocks: of}, {Share: 1, Blocks: of}}, Tall: of}, true
}

// A heading among steps has no number and goes on under itself where it is longer than its column.
func TestAHeadingAmongSteps(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Portrait, surface.Landscape} {
		d := leafkit.Desk(parts{}, &testkit.Kept[dials.Set]{})
		d.ShowTile(0)
		drawn := leaf.Shown(d, painter(t, l), "")
		if len(drawn.Cut) > 0 {
			t.Errorf("%v: cut %q", l, drawn.Cut)
		}
		testkit.Golden(t, "headings-"+string(l), drawn.Frame)
	}
}
