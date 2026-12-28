package compendium

import (
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

const (
	peopleWide, peopleTall   = 12, 9
	personLow                = 140
	patentsWide, patentsTall = 12, 14
	yearWide                 = 130
	drawingLow               = 700
)

// persons are the people in the order they lived.
func (h *History) persons(from int) leaves.Leaf {
	l := List{
		Title: "People", Credit: h.Credit, Middle: h.way("History", ""), Wide: peopleWide, Tall: peopleTall,
		Over: []leaves.Block{leaves.Bar{Title: "In the order they lived", Right: strconv.Itoa(len(h.people))}},
	}
	for _, p := range h.people {
		l.Rows = append(l.Rows, leaves.Item{Name: p.Name, Under: p.Life, Line: p.Under, Picture: h.Face(&p.Thing), Act: h.Act(told.Ref(almanac.PersonSort + "/" + p.ID))})
	}
	return l.Leaf(from)
}

func (h *History) person(id string) (leaves.Leaf, bool) {
	p := h.Of.People.One(id)
	if p == nil {
		return leaves.Leaf{}, false
	}
	of := Page{Ref: told.Ref(almanac.PersonSort + "/" + id), Thing: &p.Thing, Facts: [][2]string{{"Lived", p.Life}}, Shots: 1}
	for _, o := range h.people {
		of.Beside = append(of.Beside, told.Ref(almanac.PersonSort+"/"+o.ID))
	}
	rows := leaves.Items{First: dateWide, Low: momentLow}
	for _, m := range h.moments {
		for _, is := range p.Moments {
			if m.ID == is {
				rows.Rows = append(rows.Rows, h.row(m))
			}
		}
	}
	if len(rows.Rows) > 0 {
		title := "The moment"
		if len(rows.Rows) > 1 {
			title = "The moments"
		}
		of.More = []leaves.Block{leaves.Bar{Title: title}, rows}
	}
	return h.Pages.Leaf(of), true
}

const patentCredit = "Google Patents: numbers, titles, names and dates."

// patents are a list; there is no page of them where there are none.
func (h *History) patents(from int) (leaves.Leaf, bool) {
	l := List{Title: "Patents", Credit: patentCredit, Middle: h.way("History", ""), Wide: patentsWide, Tall: patentsTall, First: yearWide}
	for _, p := range h.Of.Patents.All() {
		l.Rows = append(l.Rows, leaves.Item{Before: strconv.Itoa(p.Year), Name: p.Title, Under: p.Inventor, Picture: h.Picture(p.Drawing), Act: h.Act(told.Ref(almanac.PatentSort + "/" + p.ID))})
	}
	return l.Leaf(from), len(l.Rows) > 0
}

func (h *History) patent(id string) (leaves.Leaf, bool) {
	p := h.Of.Patents.One(id)
	if p == nil {
		return leaves.Leaf{}, false
	}
	ref := told.Ref(almanac.PatentSort + "/" + id)
	about := []leaves.Block{leaves.Name{Name: p.Title, Under: p.ID}, leaves.Facts{Rows: [][2]string{{"Inventor", p.Inventor}, {"Filed", p.Filed}, {"Granted", p.Granted}}}}
	out := leaves.Leaf{
		Title: "Patent", Called: p.Title, Kind: Sourced, Credit: patentCredit, Matter: matter(ref, p.Title), Middle: h.Pages.Homes[almanac.PatentSort].Back,
		Arrows: true, Wide: []leaves.Column{{Share: 1, Blocks: about}}, Tall: about,
	}
	var all []told.Ref
	for _, o := range h.Of.Patents.All() {
		all = append(all, told.Ref(almanac.PatentSort+"/"+o.ID))
	}
	out.Before, out.After = h.beside(all, ref)
	if shot := h.Shot(p.Drawing, drawingLow, 0, 1); shot != nil {
		out.Wide = []leaves.Column{{Share: 1, Blocks: shot}, {Share: 1, Blocks: about}}
		out.Tall = flat(shot, about)
	}
	return out, true
}
