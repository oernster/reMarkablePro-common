package almanac

import (
	"fmt"
	"slices"

	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// faults are what is wrong with what is held.
type faults []string

func (f *faults) unless(holds bool, who, says string, of ...any) {
	if !holds {
		*f = append(*f, who+": "+fmt.Sprintf(says, of...))
	}
}

// once holds every ID of a list to being there once and not empty.
func once[T any](f *faults, what string, l *keyed.List[T]) {
	seen := map[string]bool{}
	for i := range l.All() {
		id := l.ID(&l.All()[i])
		f.unless(id != "" && !seen[id], what, "%q is there twice or has no ID", id)
		seen[id] = true
	}
}

// Faults are what is wrong with it: a name that is of nothing, a thing with no name, a photograph that no
// page shows. pages are the pages of the app that a Ref may name.
func (a *Almanac) Faults(pages ...string) []string {
	var f faults
	shown := map[string]bool{}
	shots := func(who string, ids ...string) {
		for _, id := range ids {
			f.unless(a.Gallery.One(id) != nil, who, "no photograph %q", id)
			shown[id] = true
		}
	}
	leads := func(who string, refs ...told.Ref) {
		for _, r := range refs {
			sort, id := r.Of()
			f.unless(a.Has(r) || sort == PageSort && slices.Contains(pages, id), who, "leads to %q, which is not there", r)
		}
	}
	thing := func(who string, t *Thing) {
		f.unless(t.Name != "", who, "has no name")
		for _, w := range t.Words {
			f.unless(len(w.Sentences) > 0 && w.From.Name != "", who, "has words with no source")
		}
		shots(who, t.Photographs...)
		leads(who, t.See...)
	}
	for _, sort := range a.Sorts() {
		once(&f, sort, a.Of(sort))
		f.unless(sort != "", "a thing", "has no sort")
	}
	once(&f, "moments", a.Moments)
	once(&f, "people", a.People)
	once(&f, "recipes", a.Recipes)
	once(&f, "patents", a.Patents)
	once(&f, "warnings", a.Warnings)
	once(&f, "foods", a.Foods)
	once(&f, "photographs", a.Gallery.List)
	for i := range a.Things {
		thing(a.Things[i].Sort+"/"+a.Things[i].ID, &a.Things[i])
	}
	for i := range a.Moments.All() {
		m := &a.Moments.All()[i]
		thing(m.ID, &m.Thing)
		f.unless(m.Date != "" && m.Region != "" && m.Kind != "", m.ID, "has no date, no part of the world or no kind")
		for _, p := range m.People {
			f.unless(a.People.One(p) != nil, m.ID, "no person %q", p)
		}
	}
	for i := range a.People.All() {
		p := &a.People.All()[i]
		thing(p.ID, &p.Thing)
		for _, m := range p.Moments {
			f.unless(a.Moments.One(m) != nil, p.ID, "no moment %q", m)
		}
	}
	for _, r := range a.Recipes.All() {
		f.unless(r.Name != "" && r.Book != "" && r.Group != "", r.ID, "has no name, no book or no group")
		f.unless(len(r.Steps)+len(r.Printed) > 0, r.ID, "says nothing")
		if r.Of != "" {
			leads(r.ID, r.Of)
		}
		for _, w := range r.Warns {
			f.unless(a.Warnings.One(w) != nil, r.ID, "no warning %q", w)
		}
		shots(r.ID, r.Photographs...)
	}
	for _, p := range a.Patents.All() {
		if p.Drawing != "" {
			shots(p.ID, p.Drawing)
		}
	}
	return f
}

// Sorts are the sorts of the things, each once, in the order they are first met.
func (a *Almanac) Sorts() (out []string) {
	for _, t := range a.Things {
		if !slices.Contains(out, t.Sort) {
			out = append(out, t.Sort)
		}
	}
	return out
}
