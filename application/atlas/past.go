package atlas

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
)

// TimesAt is where a reader is among what happened. Region and Sort are the part of the world and
// the sort of event chosen, empty for all. Moment is the ID of the one last looked at or of the first
// on the page the lines were changed on. ByEvent says that a line of time stands for a sort of event,
// not for a part of the world: what is chosen is one of those lines.
type TimesAt struct {
	Region, Sort, Moment string
	ByEvent              bool
}

// Chosen is the name of the line of time chosen; empty for none.
func (at TimesAt) Chosen() string { return cmp.Or(at.Region, at.Sort) }

// LayOut lists everything, with a line of time for each sort of event or for each part of the world.
func (at *TimesAt) LayOut(byEvent bool) { at.ByEvent, at.Region, at.Sort = byEvent, "", "" }

// Past is all that happened, in order, with the names that its lines of time have in the data. On
// tells the parts of the world one stands on, its own first, with its sort.
type Past[T any] struct {
	Of             *keyed.List[T]
	Regions, Sorts []string
	On             func(*T) (regions []string, sort string)
}

func (p Past[T]) lines(at TimesAt) []string {
	if at.ByEvent {
		return p.Sorts
	}
	return p.Regions
}

func (p Past[T]) on(at TimesAt, one *T) []string {
	regions, sort := p.On(one)
	if at.ByEvent {
		return []string{sort}
	}
	return regions
}

// Mend takes away a choice that there is not.
func (p Past[T]) Mend(at *TimesAt) {
	if at.ByEvent || !slices.Contains(p.Regions, at.Region) {
		at.Region = ""
	}
	if !at.ByEvent || !slices.Contains(p.Sorts, at.Sort) {
		at.Sort = ""
	}
}

// Listed are those on the line chosen, in their order; all of them for none.
func (p Past[T]) Listed(at TimesAt) []*T {
	chosen := at.Chosen()
	return p.Of.Where(func(one *T) bool { return chosen == "" || slices.Contains(p.on(at, one), chosen) })
}

// Choose lists those of the line in place i; all of them again where it was the one chosen.
func (p Past[T]) Choose(at *TimesAt, i int) {
	name := p.lines(*at)[i]
	if name == at.Chosen() {
		name = ""
	}
	if at.ByEvent {
		at.Sort = name
	} else {
		at.Region = name
	}
}

// StayAt keeps the list at the one in place i of them all when its lines change.
func (p Past[T]) StayAt(at *TimesAt, i int) { at.Moment = p.Of.ID(&p.Of.All()[i]) }

// Step goes n on from the one last looked at, round those listed; round all of them from one that is
// not among those.
func (p Past[T]) Step(at *TimesAt, n int) {
	listed := p.Listed(*at)
	if i := slices.Index(listed, p.Of.One(at.Moment)); i >= 0 {
		at.Moment = p.Of.ID(listed[(i+n+len(listed))%len(listed)])
		return
	}
	at.Moment = p.Of.Beside(at.Moment, n)
}

// Row is one as the list has it: told is its year with its words.
func (p Past[T]) Row(at TimesAt, one *T, told func(*T) Happened) Happened {
	row, lines, on := told(one), p.lines(at), p.on(at, one)
	row.At, row.Line = p.Of.Place(p.Of.ID(one)), slices.Index(lines, on[0])
	for _, name := range on[1:] {
		row.Others = append(row.Others, slices.Index(lines, name))
	}
	return row
}

// Times is the page of what is listed under the lines of time, each called as called says. The pace
// goes on until everything is on it.
func (p Past[T]) Times(at TimesAt, pace dates.Pace, called func(name string) string, told func(*T) Happened) Times {
	var page Times
	for _, name := range p.lines(at) {
		page.Lines = append(page.Lines, TimeLine{Name: called(name), On: name == at.Chosen()})
	}
	var years []int
	all := p.Of.All()
	for i := range all {
		row := p.Row(at, &all[i], told)
		years = append(years, row.Year)
		for _, line := range append([]int{row.Line}, row.Others...) {
			page.Lines[line].Years = append(page.Lines[line].Years, row.Year)
		}
	}
	page.Pace = pace.Holding(years)
	last := p.Of.Place(at.Moment)
	for _, one := range p.Listed(at) {
		row := p.Row(at, one, told)
		if row.At < last {
			page.Chosen++
		}
		page.Rows = append(page.Rows, row)
	}
	page.Chosen = max(0, min(page.Chosen, len(page.Rows)-1))
	return page
}

// AboutTheDots is what a page About these figures says of the dots on the lines of time.
const AboutTheDots = "A yellow dot marks a moment that is listed on the page. Dots with no room beside one another are drawn as one, with the number of moments it stands for."

// Nearest are the moments of a list but the one in place at, the nearest to it in the order first.
func Nearest(of []Happened, at int) []Happened {
	of = slices.DeleteFunc(slices.Clone(of), func(r Happened) bool { return r.At == at })
	far := func(r Happened) int { return max(r.At-at, at-r.At) }
	slices.SortStableFunc(of, func(a, b Happened) int { return cmp.Compare(far(a), far(b)) })
	return of
}
