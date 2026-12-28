package atlas_test

import (
	"bytes"
	"image"
	"maps"
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
)

// The ways on from a page answer in their order, apart from each other and over the buttons of
// the page; more rows take more of the page, one row alone does not. Words beside them take less of it.
func TestLeadOn(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		g := p.Shell()
		x, room := g.Across()
		at := g.Leads(x, room)
		long := []string{"Pendulum clock", "Water-driven astronomical clock tower", "Compensated pendulum", "Constant-force escapement", "Christiaan Huygens", "Wide swings take longer", "Grasshopper escapement"}
		one := at
		one.OneRow = true
		beside := at
		beside.Beside = true
		for _, c := range []struct {
			what  string
			names []string
			at    atlas.Leads
			rows  int
		}{{"none", nil, at, 0}, {"none in one row", nil, one, 0}, {"two", long[:2], at, 1}, {"many", long, at, 0}, {"four in one row", long[2:6], one, 1}, {"beside", long[:1], beside, 1}, {"none beside", nil, beside, 0}} {
			s := p.Head(head)
			top := s.Over(c.names, c.at)
			s.LeadOn(c.names, c.at, openThing)
			d := s.Finish(head)
			f.Fits(c.what, d)
			if c.what == "beside" && top <= s.Over(c.names, at) {
				f.Errorf("the words beside a row take as much as over it: %d", top)
			}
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

// In an app that asks for whole leads a row breaks before its names are made smaller: each button has
// room for its name at full size. Names of like length are shared out evenly.
func TestLeadsBreakBeforeTheyShrink(t *testing.T) {
	names := []string{"Caturra", "Mundo Novo", "Pacas", "Orange and red Bourbon", "French Mission", "Typica", "1715: Coffee reaches the Isle of Bourbon"}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		const beside = 78 // what a button takes beside its name
		g := atlas.For(l)
		g.WholeLeads = true
		p := painterOf(g, f.Fonts)
		for _, some := range [][]string{names, names[:5]} {
			s, inRow := p.Head(head), map[int]int{}
			s.LeadOn(some, g.Leads(g.Across()), openThing)
			for _, spot := range s.Finish(head).Spots {
				if spot.Act != openThing {
					continue
				}
				inRow[spot.Box.Min.Y]++
				if asks := s.WidthOf(some[spot.At], atlas.KeyPx, canvas.Sans) + beside; spot.Box.Dx() < asks {
					f.Errorf("%s has %d of the %d it asks", some[spot.At], spot.Box.Dx(), asks)
				}
			}
			counts := slices.Sorted(maps.Values(inRow))
			if len(some) == 5 && counts[len(counts)-1]-counts[0] > 1 {
				f.Errorf("%d names stand as %v", len(some), counts)
			}
		}
	})
}

// The ways on stand under "See also" unless they are given a title of their own.
func TestLeadsMayBeCalledSomethingElse(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		drawn := func(title string) []byte {
			at := p.Shell().Leads(p.Shell().Across())
			at.Title = title
			s := p.Head(head)
			s.LeadOn([]string{"Pendulum clock"}, at, openThing)
			return s.Finish(head).Frame.Pix
		}
		if usual := drawn(""); !bytes.Equal(usual, drawn("See also")) || bytes.Equal(usual, drawn("In the story")) {
			f.Error("the title is not the one given")
		}
	})
}
