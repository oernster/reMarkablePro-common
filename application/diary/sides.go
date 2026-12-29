package diary

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// PickView is the page that some entries of a sort are chosen on: the sort is the ID of its place, the
// numbers of those chosen its With.
const PickView = "pick"

// The least and the most that stand side by side.
const (
	leastSide = 2
	mostSide  = 3
)

// Picking is the page to choose entries of a sort on, with those numbers chosen already.
func (d *Diary) Picking(sort string, with string) leaves.Link {
	return leaves.Link{Subject: d.Subject, Place: leaves.Place{View: PickView, ID: sort, With: with}}
}

func numbers(of []record.Entry) string {
	out := make([]string, len(of))
	for i, e := range of {
		out[i] = strconv.Itoa(e.No)
	}
	return strings.Join(out, ",")
}

// Chosen are the entries of a sort that numbers name, in that order, those that are there still.
func (d *Diary) Chosen(sort, with string) (out []record.Entry) {
	for _, no := range strings.Split(with, ",") {
		if e, has := d.One(no); has && e.Sort == sort && len(out) < mostSide {
			out = append(out, e)
		}
	}
	return out
}

// Pick is the page to choose on from among some entries of a sort. to is the page that has them side by side;
// says is the field each row shows. Before are the buttons in front of the one that goes there.
func (d *Diary) Pick(all []record.Entry, sort string, at leaves.Link, says string, to func(with string) leaves.Link, before ...leaves.Button) leaves.Leaf {
	const wide, tall, wideMost, tallMost = 8, 8, 176, 220
	out := d.Leaf("Side by side", "", leaves.Button{}, before...)
	if len(all) < leastSide {
		return Both(out, leaves.Name{Name: "Two are needed"}, Said("Once there are two "+d.SortOf(sort).Many+", choose two or three here to see them side by side."))
	}
	chosen := d.Chosen(sort, at.With)
	if len(chosen) >= leastSide {
		out.Foot = append(out.Foot, way("Put them side by side", to(numbers(chosen))))
	}
	rows := d.Kept(all, says, func(e record.Entry) leaves.Act {
		is := func(o record.Entry) bool { return o.No == e.No }
		now := slices.DeleteFunc(slices.Clone(chosen), is)
		if len(now) == len(chosen) {
			now = append(now, e)
		}
		link := d.Picking(sort, numbers(now[max(0, len(now)-mostSide):])) // the first chosen makes room for a fourth
		link.From = at.From
		return leaves.To(link)
	})
	for i, e := range all {
		rows[i].On = slices.ContainsFunc(chosen, func(o record.Entry) bool { return o.No == e.No })
	}
	page := func(each, most int) []leaves.Block {
		part := leaves.PartOf(len(all), each, at.From)
		return []leaves.Block{leaves.Bar{Title: "Choose two or three", Right: strconv.Itoa(len(chosen)) + " chosen"}, leaves.Entries{Rows: rows[part.From:part.To], Boxes: true, Most: most}}
	}
	out.Listing = leaves.Listing{Rows: len(all), Wide: wide, Tall: tall}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wide, wideMost)}}, page(tall, tallMost)
	return out
}

// Compare has some fields of entries side by side, after their rating where that is asked for.
func (d *Diary) Compare(of []record.Entry, rated bool, fields ...record.Field) (out leaves.Side) {
	row := func(label string, cell func(record.Entry) leaves.Cell) leaves.Compared {
		to := leaves.Compared{Label: label}
		for _, e := range of {
			to.Cells = append(to.Cells, cell(e))
		}
		return to
	}
	for _, e := range of {
		out.Heads = append(out.Heads, d.Head(e))
	}
	if rated {
		out.Rows = append(out.Rows, row("Rating", func(e record.Entry) leaves.Cell { return leaves.Cell{Rating: e.Rating, Most: record.MostRating} }))
	}
	for _, f := range fields {
		out.Rows = append(out.Rows, row(f.Name, func(e record.Entry) leaves.Cell { return leaves.Cell{Words: f.Of(e)} }))
	}
	return out
}
