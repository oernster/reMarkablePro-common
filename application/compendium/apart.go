package compendium

import (
	"slices"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// thePage is what a page that is not of one thing is, beside a thing of its name.
const thePage = "the page"

// Apart is the page at a place with ways on that can be told apart. A way with the name of the page itself
// or of another in its row says what it leads to as well: "Popo, the custom". Where that is the same for
// both, what stands under the thing's name tells them apart.
func (p Pages) Apart(at leaves.Link, of leaves.Leaf) leaves.Leaf {
	name := of.Called
	if name == "" {
		name = of.Title
	}
	blocks := func(all []leaves.Block) []leaves.Block {
		out := slices.Clone(all)
		for i, b := range out {
			if see, is := b.(leaves.See); is {
				see.Ways = p.apart(at, name, see.Ways)
				out[i] = see
			}
		}
		return out
	}
	of.Wide = slices.Clone(of.Wide)
	for i := range of.Wide {
		of.Wide[i].Blocks = blocks(of.Wide[i].Blocks)
	}
	of.Tall = blocks(of.Tall)
	return of
}

func (p Pages) apart(at leaves.Link, name string, ways []leaves.Button) []leaves.Button {
	out := slices.Clone(ways)
	for i, w := range ways {
		sort, under := p.sort(w.Act.Link)
		same, alike := false, false // a name that is there again; one of the same sort
		if w.Label == name {
			own, _ := p.sort(at)
			same, alike = true, own == sort
		}
		for k, o := range ways {
			if k != i && o.Label == w.Label {
				other, _ := p.sort(o.Act.Link)
				same, alike = true, alike || other == sort
			}
		}
		if alike {
			sort = under
		}
		if same && sort != "" {
			out[i].Label = w.Label + ", " + sort
		}
	}
	return out
}

// sort is what a place is the page of, in words, and what stands under the name of the thing it is of.
func (p Pages) sort(at leaves.Link) (sort, under string) {
	for of, home := range p.Homes {
		if at.ID == "" || at.Subject != home.Subject || at.View != home.View {
			continue
		}
		switch of {
		case almanac.RecipeSort:
			under = p.Of.Recipes.One(at.ID).Book
		case almanac.MomentSort:
			under = p.Of.Moments.One(at.ID).Date
		case almanac.PatentSort:
			under = p.Of.Patents.One(at.ID).Inventor
		default:
			under = p.Of.One(told.Ref(of + "/" + at.ID)).Under
		}
		return home.One, under
	}
	return thePage, ""
}
