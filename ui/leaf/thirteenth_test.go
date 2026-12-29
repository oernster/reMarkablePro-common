package leaf_test

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/testkit/leafkit/sample"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/leaf"
)

// crowded is the sample with one tile more than the grid holds, beside one thing of the day or under two.
type crowded struct {
	sample.Book
	two bool
}

const crowd = 13

func (c crowded) Front() leaves.Front {
	of := c.Book.Front()
	if c.two {
		of = paired{}.Front()
	}
	for len(of.Tiles) < crowd {
		of.Tiles = append(of.Tiles, of.Tiles[1])
	}
	of.Tiles[crowd-1].Name = "Yours"
	return of
}

// Every tile of a crowded front page has a place of its own that opens its subject.
func TestAThirteenthTile(t *testing.T) {
	t.Parallel()
	for name, two := range map[string]bool{"one-day": false, "two-days": true} {
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			t.Run(name+"-"+string(l), func(t *testing.T) {
				t.Parallel()
				drawn := leaf.Shown(leafkit.Desk(crowded{two: two}, &testkit.Kept[dials.Set]{}), painter(t, l), "")
				if len(drawn.Cut) > 0 {
					t.Errorf("cut: %q", drawn.Cut)
				}
				var all []image.Rectangle
				tiles := map[int]bool{}
				for _, s := range drawn.Spots {
					for _, o := range all {
						if s.Box.Overlaps(o) {
							t.Errorf("%v lies over %v", s.Box, o)
						}
					}
					all = append(all, s.Box)
					if s.Act == atlas.Open {
						tiles[s.At] = true
					}
				}
				if len(tiles) != crowd {
					t.Errorf("%d tiles open something", len(tiles))
				}
				testkit.Golden(t, "thirteen-"+name+"-"+string(l), drawn.Frame)
			})
		}
	}
}

// beside is a page headed by hand with things side by side: one line, several and more than there is room for.
type beside struct{ sample.Book }

func (beside) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	typed := func(s string) leaves.Cell { return leaves.Cell{Words: ink.Words{Typed: s}} }
	of := []leaves.Block{
		leaves.Name{Hand: ledger.Stroke(0, 0).Strokes, Under: "as it was written"},
		leaves.Side{Heads: []ink.Words{{Typed: "First"}, {Typed: "Second"}, ledger.Stroke(0, 0)}, Rows: []leaves.Compared{
			{Label: "Short", Cells: []leaves.Cell{typed("dry"), {}, {Words: ledger.Stroke(0, 0)}}},
			{Label: "Its words", Cells: []leaves.Cell{typed("honey, pear, a cold hearth, wet rope and old wood"), typed("smoke"), {Rating: 3, Most: 5}}},
			{Label: "At length", Cells: []leaves.Cell{typed(strings.Repeat("a good many words ", 12)), typed(strings.Repeat("Wm", 40)), {}}},
		}},
		leaves.Say{Words: []string{"What stands under them is clear of them."}},
		leaves.Choices{Across: 2, Cut: true, Of: []leaves.Button{{Label: strings.Repeat("a flour with a long name ", 6)}, {Label: "Rye", On: true}}},
		leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Big{Label: "The recipe, without something unnamed", Value: "9,999,999.90"}}}, {Share: 1, Blocks: []leaves.Block{leaves.Items{}}}}},
		leaves.Entries{Rows: []leaves.Kept{{Name: ledger.Stroke(0, 0), Under: "12 March 2026", Says: ledger.Stroke(0, 0), Rating: 2, Most: 5, End: "1,234 g"}, {Name: ink.Words{Typed: "Typed"}, Under: "11 March 2026", Says: ink.Words{Typed: strings.Repeat("long words ", 9)}, Rating: 2, Most: 5, End: "70%"}}},
	}
	return leaves.Leaf{Title: "Beside", Credit: "Made up.", Wide: []leaves.Column{{Share: 1, Blocks: of}}, Tall: of}, true
}

// What is long goes on under itself in its own column; nothing is cut without its three points.
func TestSideBySideInLines(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		t.Run(string(l), func(t *testing.T) {
			t.Parallel()
			d := leafkit.Desk(beside{}, &testkit.Kept[dials.Set]{})
			d.ShowTile(0)
			drawn := leaf.Shown(d, painter(t, l), "")
			if len(drawn.Cut) > 0 {
				t.Errorf("cut: %q", drawn.Cut)
			}
			testkit.Golden(t, "beside-"+string(l), drawn.Frame)
		})
	}
}

// A crowded page of things side by side gives up lines before it runs over its foot.
func TestSideBySideGivesUpLines(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		d := leafkit.Desk(packed{}, &testkit.Kept[dials.Set]{})
		d.ShowTile(0)
		if drawn := leaf.Shown(d, painter(t, l), ""); len(drawn.Cut) > 0 {
			t.Errorf("%s cuts %q", l, drawn.Cut)
		}
	}
}

// packed is as many long rows side by side as there is room for on one line each.
type packed struct{ sample.Book }

func (packed) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	const rows = 18
	long := leaves.Cell{Words: ink.Words{Typed: strings.Repeat("a good many words ", 12)}}
	of := leaves.Side{Heads: []ink.Words{{Typed: "First"}, {Typed: "Second"}}}
	for range rows {
		of.Rows = append(of.Rows, leaves.Compared{Label: "At length", Cells: []leaves.Cell{long, long}})
	}
	return leaves.Leaf{Title: "Packed", Credit: "Made up.", Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{of}}}, Tall: []leaves.Block{of}}, true
}
