package atlas_test

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
)

// The ways on from a page answer in their order, apart from each other and over the buttons of
// the page; more rows take more of the page, one row alone does not.
func TestLeadOn(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		g := p.Shell()
		x, room := g.Across()
		at := g.Leads(x, room)
		long := []string{"Pendulum clock", "Water-driven astronomical clock tower", "Compensated pendulum", "Constant-force escapement", "Christiaan Huygens", "Wide swings take longer", "Grasshopper escapement"}
		one := at
		one.OneRow = true
		for _, c := range []struct {
			what  string
			names []string
			at    atlas.Leads
			rows  int
		}{{"none", nil, at, 0}, {"none in one row", nil, one, 0}, {"two", long[:2], at, 1}, {"many", long, at, 0}, {"four in one row", long[2:6], one, 1}} {
			s := p.Head(head)
			top := s.Over(c.names, c.at)
			s.LeadOn(c.names, c.at, openThing)
			d := s.Finish(head)
			f.Fits(c.what, d)
			var order, tops []int
			var last image.Rectangle
			for _, spot := range d.Spots {
				if spot.Act != openThing {
					continue
				}
				if order = append(order, spot.At); spot.Box.Overlaps(last) || spot.Box.Min.Y < top || spot.Box.Max.Y > g.End() || spot.Box.Dy() != atlas.LeadTall || spot.Box.Max.X > x+room {
					f.Errorf("%s: a way on is at %v", c.what, spot.Box)
				}
				if last = spot.Box; !slices.Contains(tops, last.Min.Y) {
					tops = append(tops, last.Min.Y)
				}
			}
			if len(order) != len(c.names) || !slices.IsSorted(order) {
				f.Errorf("%s: they answer %v", c.what, order)
			}
			if c.what == "many" {
				if len(tops) < 2 || top >= s.Over(long[:2], c.at) {
					f.Errorf("many have %d rows from %d", len(tops), top)
				}
			} else if len(tops) != c.rows {
				f.Errorf("%s: %d rows", c.what, len(tops))
			}
		}
	})
}
