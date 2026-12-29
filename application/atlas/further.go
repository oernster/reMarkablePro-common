package atlas

import (
	"cmp"
	"slices"
)

// Further is another name of a thing, such as its Latin one or that in another language. Says is what
// its row then shows before the rest, so that it is plain why it was found; empty for what the row says.
type Further struct{ Name, Says string }

// further adds to the rows those found by a name that is not the thing's own, each once.
func (d *Desk[S, P]) further(typed string, rows []Listed) []Listed {
	found := d.others.Find(typed)
	slices.SortStableFunc(found, func(i, j int) int {
		return cmp.Or(cmp.Compare(d.tied[i].plain(), d.tied[j].plain()), cmp.Compare(d.things[d.tied[i].at].Name, d.things[d.tied[j].at].Name))
	})
	for _, i := range found {
		of := d.tied[i]
		if slices.ContainsFunc(rows, func(l Listed) bool { return l.At == of.at }) {
			continue
		}
		under := d.things[of.at].Under
		if of.says != "" && under != "" {
			under = "; " + under
		}
		rows = append(rows, Listed{At: of.at, Name: d.things[of.at].Name, Under: of.says + under})
	}
	return rows
}

// told adds to the rows the things that are found in what is told of them, each once.
func (d *Desk[S, P]) told(typed string, rows []Listed) []Listed {
	named := rows
	for _, i := range d.within.Find(typed) {
		if !slices.ContainsFunc(named, func(l Listed) bool { return l.At == i }) {
			rows = append(rows, Listed{At: i, Name: d.things[i].Name, Under: within(d.things[i].Under)})
		}
	}
	return rows
}

// led puts the rows of things that lead before the rest.
func (d *Desk[S, P]) led(rows []Listed) []Listed {
	last := func(l Listed) int {
		if d.things[l.At].Leads {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(rows, func(a, b Listed) int { return cmp.Compare(last(a), last(b)) })
	return rows
}

// other is a further name's thing and what its row says of it.
type other struct {
	at   int
	says string
}

// plain puts the names that the rows show anyway before the others.
func (o other) plain() int { return min(len(o.says), 1) }

// know keeps the further names of the thing in place i.
func (d *Desk[S, P]) know(i int, names []Further) {
	for _, n := range names {
		d.others.Add(len(d.tied), n.Name)
		d.tied = append(d.tied, other{i, n.Says})
	}
}
