package leaf_test

import (
	"slices"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/sample"
	"remarkablepro-common/ui/leaf"
)

// heads is a page of words that read upwards: one that fits, one that fits at its least size and one that is too long.
type heads struct{ sample.Book }

var headed = []string{"salt", "too stiff or too slack", "sugar, milk, malt and whatever else goes in"}

func (heads) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	of := []leaves.Block{leaves.Draw{Low: 300, Most: 300, What: func(r leaves.Room) (out []leaves.Mark) {
		for i, h := range headed {
			out = append(out, leaves.Text{Words: h, X: 60 * float64(i+1), Y: r.H, Px: 40, Least: 26, Looks: leaves.Bold, Room: r.H, Up: true})
		}
		return out
	}}}
	return leaves.Leaf{Title: "Heads", Wide: []leaves.Column{{Share: 1, Blocks: of}}, Tall: of}, true
}

// Words that read upwards become smaller where they are longer than their room; at their least size they are told of as cut.
func TestWordsThatReadUpwards(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Portrait, surface.Landscape} {
		d := leafkit.Desk(heads{}, &testkit.Kept[dials.Set]{})
		d.ShowTile(0)
		if cut := leaf.Shown(d, painter(t, l), "").Cut; !slices.Equal(cut, headed[2:]) {
			t.Errorf("%v: cut %q", l, cut)
		}
	}
}
