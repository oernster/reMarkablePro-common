package compendium

import (
	"cmp"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// List is a page of rows that may take more than one. Wide and Tall are how many rows a page of each
// layout has, 0 for the usual; the landscape one has them in two columns. First is how wide what stands
// before the names is.
type List struct {
	Title, Kind, Credit string
	Rows                []leaves.Item
	Wide, Tall          int
	First               int
	// Over stands over the rows.
	Over   []leaves.Block
	Middle leaves.Button
	Foot   []leaves.Button
}

const (
	rowsWide, rowsTall = 18, 17
	rowLow, rowMost    = 84, 150
)

// Leaf is the list from a row on.
func (l List) Leaf(from int) leaves.Leaf {
	wide, tall := cmp.Or(l.Wide, rowsWide), cmp.Or(l.Tall, rowsTall)
	rows := func(each, across int) []leaves.Block {
		part := leaves.PartOf(len(l.Rows), each, from)
		return flat(l.Over, []leaves.Block{leaves.Items{Rows: l.Rows[part.From:part.To], First: l.First, Across: across, Low: rowLow, Most: rowMost}})
	}
	return leaves.Leaf{
		Title: l.Title, Kind: cmp.Or(l.Kind, Sourced), Credit: l.Credit, Middle: l.Middle, Foot: l.Foot,
		Listing: leaves.Listing{Rows: len(l.Rows), Wide: wide, Tall: tall},
		Wide:    []leaves.Column{{Share: 1, Blocks: rows(wide, 2)}}, Tall: rows(tall, 1),
	}
}

// Rows are things as rows of a list, each opening its page; those with a photograph show it.
func (p Pages) Rows(sort string, all []*almanac.Thing) (out []leaves.Item) {
	for _, t := range all {
		out = append(out, leaves.Item{Name: t.Name, Under: t.Under, Picture: p.Face(t), Act: p.Act(told.Ref(sort + "/" + t.ID))})
	}
	return out
}

// Cards are things as cards, the first n of them that have a photograph; 0 for all.
func (p Pages) Cards(sort string, all []*almanac.Thing, n int) (out []leaves.Card) {
	for _, t := range all {
		if face := p.Face(t); face.Has() && (n == 0 || len(out) < n) {
			out = append(out, leaves.Card{Name: t.Name, Picture: face, Act: p.Act(told.Ref(sort + "/" + t.ID))})
		}
	}
	return out
}
