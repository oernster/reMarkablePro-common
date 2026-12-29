// Package small is a small made-up atlas, of the planets and the tides, which the
// shared desk and the shared run loop are tested over.
package small

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit"
)

// Subject is one of the atlas's: the planets, a list with a page for
// each; the tides, which are one page about nothing alone until High is set.
type Subject int

const (
	Front Subject = iota
	Planets
	Tides
)

func (s Subject) String() string { return [...]string{"", "Planets", "Tides"}[s] }

// Page is what is showing.
type Page struct {
	Subject Subject
	Planet  int // 0 for the list
	High    bool
}

// Of, At and With are what the shared desk asks of a page.
func (p Page) Of() Subject       { return p.Subject }
func (p Page) At(s Subject) Page { p.Subject = s; return p }
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Planets:
		p.Planet = from.Planet
	case Tides:
		p.High = from.High
	}
	return p
}

var names = []string{"", "Mercury", "Venus", "Earth"}

// Desk is the atlas's own, with what its state and its notes are kept in.
type Desk struct {
	*atlas.Desk[Subject, Page]
	Now   Page
	Kept  *testkit.Kept[atlas.State[Page]]
	Books *testkit.Notebooks[string]
	Log   *testkit.Log
	alter func([]atlas.Findable[Page]) // what Find finds, where a test has more to it
}

// Open is the desk with some bookmarks.
func Open(marks ...Page) *Desk {
	return Reopen(&testkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, &testkit.Notebooks[string]{})
}

// Reopen is the desk over what another kept.
func Reopen(kept *testkit.Kept[atlas.State[Page]], books *testkit.Notebooks[string]) *Desk {
	return Named(kept, books, nil)
}

// Named is Reopen for a desk whose subjects are called something else.
func Named(kept *testkit.Kept[atlas.State[Page]], books *testkit.Notebooks[string], called func(Subject) string) *Desk {
	return (&Desk{Kept: kept, Books: books, Log: &testkit.Log{}}).open(called)
}

// Further is Open for a desk whose planets are found by what alter gives them besides.
func Further(alter func([]atlas.Findable[Page])) *Desk {
	return (&Desk{Kept: &testkit.Kept[atlas.State[Page]]{}, Books: &testkit.Notebooks[string]{}, Log: &testkit.Log{}, alter: alter}).open(nil)
}

func (d *Desk) open(called func(Subject) string) *Desk {
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.Now, Subjects: []Subject{Planets, Tides}, Topic: d.topic, NotFor: "Not for sailing.", Called: called,
		On: func(p Page) atlas.Topic[Page] { return (&Desk{Now: p}).topic(p.Subject) },
	}, d.Kept, d.Books, d.Log)
	return d
}

func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	switch s {
	case Planets:
		return planets{d}
	case Tides:
		return tides{d}
	}
	return nil
}

type planets struct{ *Desk }

func (t planets) Heading() string { return Planets.String() }
func (t planets) Basis() string   { return "Measured" }
func (t planets) Credits() string { return "By nobody." }
func (t planets) Reading() string { return names[t.Now.Planet] }
func (t planets) Enter()          { t.Now.Planet = 0 }
func (t planets) Lead()           { t.Now.Planet = 0 }
func (t planets) Called() string  { return "The planet " + names[t.Now.Planet] }

func (t planets) Mend(p *Page) {
	if p.Planet < 0 || p.Planet >= len(names) {
		p.Planet = 0
	}
}

func (t planets) Step(n int) {
	if at := t.Now.Planet + n; at > 0 && at < len(names) {
		t.Now.Planet = at
	}
}

func (t planets) Matter() (atlas.Thing, bool) {
	at := t.Now.Planet
	return atlas.Thing{Key: "planet-" + strconv.Itoa(at), Name: names[at], Sort: "Planet"}, at > 0
}

func (t planets) Entries() (all []atlas.Findable[Page]) {
	for i, name := range names[1:] {
		all = append(all, atlas.Findable[Page]{
			Name: name, Under: "Planet", Also: []string{"no " + strconv.Itoa(i+1)}, Page: Page{Subject: Planets, Planet: i + 1},
		})
	}
	if t.alter != nil {
		t.alter(all)
	}
	return all
}

func (t planets) Behind() (string, []string) { return "Planets: measured", []string{"From afar."} }

// tides finds its thing by its key, since it is no entry.
type tides struct{ *Desk }

func (t tides) Heading() string { return Tides.String() }
func (t tides) Basis() string   { return "Worked out" }
func (t tides) Credits() string { return "By the moon." }
func (t tides) Reading() string { return "Tide" }
func (t tides) Mend(*Page)      {}
func (t tides) Enter()          {}
func (t tides) Lead()           {}
func (t tides) Step(int)        {}
func (t tides) Called() string  { return "The tides" }

func (t tides) Matter() (atlas.Thing, bool) {
	return atlas.Thing{Key: "tide", Name: "High water", Sort: "Tide"}, t.Now.High
}

func (t tides) Entries() []atlas.Findable[Page] { return nil }
func (t tides) Behind() (string, []string)      { return "Tides: worked out", nil }

func (t tides) Keyed(key string) (Page, bool) {
	return Page{Subject: Tides, High: true}, strings.HasPrefix(key, "tide")
}
