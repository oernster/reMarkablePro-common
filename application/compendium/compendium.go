// Package compendium is the pages of an almanac as leaves: one of a thing, a list of them, the line of
// time with its moments, people, patents, recipes and the experiments of a kitchen. An app gives where
// each stands and adds the pages that are its own.
package compendium

import (
	"cmp"
	"slices"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/told"
)

// What a page's figures and words stand on.
const (
	Sourced   = "Sources"
	Measured  = "Measured"
	WorkedOut = "Worked out"
	Schematic = "Schematic"
)

// ReadAbout is the button that has an article fetched.
const ReadAbout = "Read about it"

// Room is a page of the app that is not of one thing, with its name.
type Room struct {
	Name string
	Link leaves.Link
}

// Home is where the pages of a sort of thing are, with the way back from one. One is what one of them is,
// "the custom", said where its name alone would not tell it from another.
type Home struct {
	One     string
	Subject leaves.Subject
	View    string
	Back    leaves.Button
}

// Pages makes the pages of an almanac. Homes are by the sorts of the things, Rooms by the ID of a Ref of
// the sort almanac.PageSort. A Ref to what has neither is left out of a page.
type Pages struct {
	Of    *almanac.Almanac
	Homes map[string]Home
	Rooms map[string]Room
	// Asides are what the app says under the words of a recipe; nil for nothing.
	Asides func(*almanac.Recipe) []string
	// Also is what an app says of a recipe in facts of its own, over those of its book; nil for nothing.
	Also func(*almanac.Recipe) [][2]string
	// Whose is how an app writes whose some words and photographs are; nil for the way of Credit.
	Whose func([]cited.Words, []*gallery.Photograph) string
}

// Link is the page of what a Ref names, with its name; false for none.
func (p Pages) Link(r told.Ref) (Room, bool) {
	sort, id := r.Of()
	if sort == almanac.PageSort {
		room, has := p.Rooms[id]
		return room, has
	}
	home, has := p.Homes[sort]
	if !has || !p.Of.Has(r) {
		return Room{}, false
	}
	room := Room{Link: leaves.At(home.Subject, home.View, id)}
	switch sort {
	case almanac.RecipeSort:
		room.Name = p.Of.Recipes.One(id).Name
	case almanac.PatentSort:
		room.Name = p.Of.Patents.One(id).Title
	default:
		room.Name = p.Of.One(r).Name
	}
	return room, true
}

// Act goes to what a Ref names; it does nothing where there is none.
func (p Pages) Act(r told.Ref) leaves.Act {
	room, has := p.Link(r)
	if !has {
		return leaves.Act{}
	}
	return leaves.To(room.Link)
}

// See is the ways to what some Refs name, each once; no block where there is none of them.
func (p Pages) See(title string, refs ...told.Ref) []leaves.Block {
	var ways []leaves.Button
	for _, r := range unique(refs) {
		if room, has := p.Link(r); has {
			ways = append(ways, leaves.Button{Label: room.Name, Act: leaves.To(room.Link)})
		}
	}
	if len(ways) == 0 {
		return nil
	}
	return []leaves.Block{leaves.See{Title: title, Ways: ways}}
}

// Picture is a photograph as leaves have it; one there is not has no key.
func (p Pages) Picture(id string) leaves.Picture {
	shot := p.Of.Gallery.One(id)
	if shot == nil {
		return leaves.Picture{}
	}
	return leaves.Picture{Key: shot.ID, W: shot.Wide, H: shot.High}
}

// Face is the first photograph of a thing; one with no key where it has none.
func (p Pages) Face(t *almanac.Thing) leaves.Picture {
	if len(t.Photographs) == 0 {
		return leaves.Picture{}
	}
	return p.Picture(t.Photographs[0])
}

// Shot is a photograph with what it shows under it; no block where there is none.
func (p Pages) Shot(id string, low, tall int, weight float64) []leaves.Block {
	shot := p.Of.Gallery.One(id)
	if shot == nil {
		return nil
	}
	return []leaves.Block{leaves.Shot{Picture: p.Picture(id), Says: shot.Shows, Low: low, Tall: tall, Weight: weight}}
}

// Tellers are whose some words are, each once with its licence. Every article of Wikipedia is told as
// Wikipedia's.
func Tellers(of []cited.Words) string {
	var out []string
	for _, s := range cited.Sources(of) {
		name := s.Name
		if len(name) > len(cited.FromWiki) && name[:len(cited.FromWiki)] == cited.FromWiki {
			name = "Wikipedia"
		}
		if s.Licence != "" {
			name += ", " + s.Licence
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return joined(out, "; ")
}

func joined(of []string, by string) (out string) {
	for i, s := range of {
		if i > 0 {
			out += by
		}
		out += s
	}
	return out
}

// Credit is whose the words and the photographs of a page are.
func (p Pages) Credit(words []cited.Words, shots ...string) string {
	if p.Whose != nil {
		return p.Whose(words, p.Of.Gallery.Held(shots))
	}
	var out []string
	if said := Tellers(words); said != "" {
		out = append(out, "Words: "+said+".")
	}
	var makers []string
	for _, s := range p.Of.Gallery.Held(shots) {
		if by := s.Picture.Maker + ", " + s.Picture.Licence; !slices.Contains(makers, by) {
			makers = append(makers, by)
		}
	}
	switch len(makers) {
	case 0:
	case 1:
		out = append(out, "Picture: "+makers[0]+".")
	default:
		out = append(out, "Pictures: "+joined(makers, "; ")+".")
	}
	return joined(out, " ")
}

// Daily is the thing whose turn it is on a day, of those of some sorts that have a photograph and words;
// nil where there is none.
func (p Pages) Daily(day dates.Date, sorts ...string) (told.Ref, *almanac.Thing) {
	type one struct {
		ref told.Ref
		of  *almanac.Thing
	}
	var all []one
	for _, sort := range sorts {
		of := p.Of.Of(sort)
		for _, t := range of.Where(func(t *almanac.Thing) bool { return len(t.Photographs) > 0 && len(t.Words) > 0 }) {
			all = append(all, one{told.Ref(sort + "/" + t.ID), t})
		}
	}
	if len(all) == 0 {
		return "", nil
	}
	// By the ends of their names, so that those of one kind do not follow one another.
	slices.SortStableFunc(all, func(a, b one) int { return cmp.Compare(turned(a.of.ID), turned(b.of.ID)) })
	is := all[day.Turn(len(all))]
	return is.ref, is.of
}

func turned(s string) string {
	of := []rune(s)
	slices.Reverse(of)
	return string(of)
}

// Entries are what Find finds of some sorts.
func (p Pages) Entries(sorts ...string) (out []leaves.Entry) {
	add := func(sort string, t *almanac.Thing, under string) {
		r := told.Ref(sort + "/" + t.ID)
		if room, has := p.Link(r); has {
			out = append(out, leaves.Entry{Name: t.Name, Under: under, Also: t.Also, Key: string(r), Link: room.Link})
		}
	}
	for _, sort := range sorts {
		switch sort {
		case almanac.MomentSort:
			for i := range p.Of.Moments.All() {
				m := &p.Of.Moments.All()[i]
				add(sort, &m.Thing, m.Date)
			}
		case almanac.PersonSort:
			for i := range p.Of.People.All() {
				v := &p.Of.People.All()[i]
				add(sort, &v.Thing, v.Under)
			}
		case almanac.RecipeSort:
			for _, r := range p.Of.Recipes.All() {
				ref := told.Ref(sort + "/" + r.ID)
				if room, has := p.Link(ref); has {
					out = append(out, leaves.Entry{Name: r.Name, Under: "recipe, " + when(r), Key: string(ref), Link: room.Link})
				}
			}
		default:
			for i := range p.Of.Of(sort).All() {
				t := &p.Of.Of(sort).All()[i]
				add(sort, t, cmp.Or(t.Under, t.Group))
			}
		}
	}
	return out
}

// when is the year of a recipe, else that it is of an old book or of today.
func when(r almanac.Recipe) string {
	if r.Year > 0 {
		return strconv.Itoa(r.Year)
	}
	if r.Old {
		return "old book"
	}
	return "today"
}

// matter is what a page of a Ref is about, for its notes.
func matter(r told.Ref, name string) atlas.Thing { return atlas.Thing{Key: string(r), Name: name} }
