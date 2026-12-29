package leaves

import (
	"maps"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dials"
)

// Subject is the number of a subject; its name is the book's.
type Subject int

// String is the number, for a log.
func (s Subject) String() string { return strconv.Itoa(int(s)) }

// Page is what is showing. A bookmark is one.
type Page struct{ Link }

// Of is the subject showing; At the page another subject opens on; With the page gone to.
func (p Page) Of() Subject         { return p.Subject }
func (p Page) At(s Subject) Page   { return Page{Link{Subject: s}} }
func (p Page) With(from Page) Page { return from }

// Keeper keeps the dials over a restart.
type Keeper interface {
	// Read is what was kept; the zero one when there is nothing.
	Read() (dials.Set, error)
	Write(dials.Set) error
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	*atlas.Desk[Subject, Page]
	book     Book
	page     Page
	set      dials.Set
	settings Keeper
	log      logging.Logger
}

// Open is the desk on the front page with the dials as they were left and the bookmarks. What cannot be
// read is logged and leaves none of it.
func Open(book Book, settings Keeper, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{book: book, settings: settings, log: log}
	kept, err := settings.Read()
	if err != nil {
		log.Printf("the settings: %v", err)
	}
	d.set = book.Rack().Mended(kept)
	names := book.Subjects()
	subjects := make([]Subject, len(names))
	for i := range names {
		subjects[i] = Subject(i + 1)
	}
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: subjects, NotFor: book.NotFor(),
		Called: func(s Subject) string { return names[s-1] },
		Topic: func(s Subject) atlas.Topic[Page] {
			if s == 0 {
				return nil
			}
			return topic{Desk: d, at: d.page.Link, of: s}
		},
		On: func(p Page) atlas.Topic[Page] { return topic{Desk: d, at: p.Link, of: p.Subject} },
	}, store, books, log)
	return d
}

// Find is what a search finds, under the book's own name for it where it has one.
func (d *Desk) Find(typed string) atlas.Search {
	s := d.Desk.Find(typed)
	if of, named := d.book.(Finder); named {
		s.Title = of.FindTitle()
	}
	return s
}

// Front is the front page.
func (d *Desk) Front() Front { return d.book.Front() }

// Leaf is the page showing; false on the front page.
func (d *Desk) Leaf() (Leaf, bool) { return d.leaf(d.page.Link) }

func (d *Desk) leaf(at Link) (Leaf, bool) {
	if at.Subject == 0 {
		return Leaf{}, false
	}
	return d.book.Leaf(at, d.set)
}

// Do does what a tap asks for; an article is the run loop's to fetch. The dials are kept where they
// changed: ones that cannot be are logged and stand until the app is closed.
func (d *Desk) Do(a Act) {
	was := d.set
	for _, s := range a.Sets {
		d.set = d.book.Settled(d.rack().With(d.set, s.Dial, s.To), s.Dial)
	}
	switch a.Kind {
	case Goes:
		d.page = Page{a.Link}
	case Turns:
		for _, name := range a.Dials {
			dial := d.rack()[name]
			to := atlas.Ladder(dial.Taps).After(d.rack().At(d.set, name), a.By)
			d.set = d.book.Settled(d.rack().With(d.set, name, to), name)
		}
	case Resets:
		d.set = d.set.Without(a.Dials...)
	case Writes:
		d.page = Page{a.Do()}
	}
	if maps.Equal(was, d.set) {
		return
	}
	if err := d.settings.Write(d.set); err != nil {
		d.log.Printf("keeping the settings: %v", err)
	}
}

func (d *Desk) rack() dials.Rack { return d.book.Rack() }

// TurnTo shows the page of the list that a row is on.
func (d *Desk) TurnTo(row int) { d.page.From = max(0, row) }

// topic is a subject as the shared desk uses it, at a place of its own or of another's.
type topic struct {
	*Desk
	atlas.Bare
	at Link
	of Subject
}

// leaf is the page at the place; an empty one where there is none.
func (t topic) leaf() Leaf {
	l, _ := t.Desk.leaf(t.at)
	return l
}

func (t topic) Heading() string { return t.leaf().Title }
func (t topic) Basis() string   { return t.leaf().Kind }
func (t topic) Credits() string { return t.leaf().Credit }
func (t topic) Reading() string { return t.leaf().Article }

func (t topic) Called() string {
	l := t.leaf()
	if l.Called != "" {
		return l.Called
	}
	return l.Title
}

func (t topic) Matter() (atlas.Thing, bool) {
	m := t.leaf().Matter
	return m, m.Key != ""
}

// Mend has a page of the subject that is not there open the subject.
func (t topic) Mend(p *Page) {
	if p.Subject != t.of {
		return
	}
	if _, has := t.Desk.leaf(p.Link); !has {
		p.Place = Place{}
	}
}

// Enter is what At has done already; Lead goes back to the page the subject opens on.
func (t topic) Enter() {}
func (t topic) Lead()  { t.page.Place = Place{} }

// Entries are the things that Find finds.
func (t topic) Entries() (out []atlas.Findable[Page]) {
	for _, e := range t.book.Entries(t.of) {
		if e.Passing {
			continue
		}
		out = append(out, atlas.Findable[Page]{
			Name: e.Name, Under: e.Under, Also: e.Also, Further: e.Further, Within: e.Within, Leads: e.Leads, Page: Page{e.Link},
		})
	}
	return out
}

// Keyed is the page of the thing that a notebook is kept under.
func (t topic) Keyed(key string) (Page, bool) {
	for _, e := range t.book.Entries(t.of) {
		if e.Key == key {
			return Page{e.Link}, true
		}
	}
	return Page{}, false
}

func (t topic) Behind() (heading string, words []string) {
	return t.book.Subjects()[t.of-1], t.book.Behind(t.of)
}
