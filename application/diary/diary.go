// Package diary is what a reader writes down of their own in an app of leaves: entries of the sorts that the
// app names, entered with the pen or the keys, with recipes, what they cost, some of them side by side and
// copies of them all. The pages an app has of its own are made with the same pieces.
package diary

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// Yours is the kind of every page of the reader's own.
const Yours = "Yours"

// The fields every app has the same: what an entry is called and how many pieces were made.
const (
	Name   = "name"
	Pieces = "pieces"
)

// Sort is a kind of entry: One and Many are what one and several of them are called, Title what stands over
// the page of one and View that page. List is the page that lists them. Rated ones may have a rating, Logged
// ones a log. Marks is what the words chosen of one are called and File the table of a copy that has them all,
// each empty for none.
type Sort struct {
	ID, One, Many, Title string
	View                 string
	List                 leaves.Place
	Fields               []record.Field
	Rated, Logged        bool
	Marks, File          string
}

// Field is one of the sort's by its ID; false for none.
func (s Sort) Field(id string) (record.Field, bool) {
	i := slices.IndexFunc(s.Fields, func(f record.Field) bool { return f.ID == id })
	if i < 0 {
		return record.Field{}, false
	}
	return s.Fields[i], true
}

// Some are fields of the sort by their IDs, in that order.
func (s Sort) Some(ids ...string) (out []record.Field) {
	for _, id := range ids {
		if f, has := s.Field(id); has {
			out = append(out, f)
		}
	}
	return out
}

// App is what an app says of its diary. Called is the name of its subject, Short a shorter one for a row of buttons
// that has no room for it, Place where the pages of a
// slot stand: the page to go back to once it was entered. Choosing are the pages of the choices, by the
// IDs of their fields. Covers is what stands for a name that nobody may see yet; empty for any other.
type App struct {
	Name, Called, Short string
	Subject             leaves.Subject
	Sorts               []Sort
	Place               func(e record.Entry, slot string) leaves.Place
	Covers              func(e record.Entry) string
	Choosing            map[string]Choosing
	Recipes             Recipes
}

// Store keeps the entries. Highest is the highest number there ever was, so that none is given twice.
type Store interface {
	journal.Store[record.Entry]
	Highest() int
}

// Deps are what a diary works with. Books are the notebooks of the whole app.
type Deps struct {
	Store  Store
	Books  atlas.Notebooks
	Copies Copies
	Today  func() dates.Date
	Log    logging.Logger
}

// Diary is the reader's own pages. Only the run loop uses it.
type Diary struct {
	App
	Deps
	kept    *journal.Journal[record.Entry]
	unwrite func(key string) error
	fresh   record.Entry // a new one nothing is entered of yet; its number is 0 for none
	draft   draft
	trouble *trouble
	wrote   leaves.Link // the page written on last
	brought *brought    // the copy that is looked at; nil for none
	copied  copied
}

// Open is the diary as it was left. Unwrites has to be called before an entry is removed.
func Open(of App, with Deps) *Diary {
	d := &Diary{App: of, Deps: with, unwrite: with.Books.Remove}
	d.kept = journal.Open(with.Store, books{d}, with.Log)
	return d
}

// Unwrites has a notebook removed by what else knows of it, as the desk does.
func (d *Diary) Unwrites(by func(key string) error) { d.unwrite = by }

// before starts the key that the notes of an entry are under.
const before = "mine-"

func key(no int) string { return before + strconv.Itoa(no) }

// books are the notebooks of the entries as the journal sees them.
type books struct{ d *Diary }

func (b books) Remove(no int) error { return b.d.unwrite(key(no)) }

func (b books) Highest() int {
	most := b.d.Store.Highest()
	for _, name := range b.d.Books.Names() {
		if no, is := strings.CutPrefix(name, before); is {
			n, _ := strconv.Atoi(no) // 0 for one that is no entry's
			most = max(most, n)
		}
	}
	return most
}

// Lost says that what was written before could not be read.
func (d *Diary) Lost() bool { return d.kept.Lost() }

// NotRead is what the page a diary opens on says then.
const NotRead = "What you wrote before could not be read. The old file is kept beside a new one."

// SortOf is a sort by its ID; the zero one for none.
func (d *Diary) SortOf(id string) Sort {
	if i := slices.IndexFunc(d.Sorts, func(s Sort) bool { return s.ID == id }); i >= 0 {
		return d.Sorts[i]
	}
	return Sort{}
}

// All are the entries of a sort, the latest first.
func (d *Diary) All(sort string) (out []record.Entry) {
	for _, e := range d.kept.Entries() {
		if e.Sort == sort {
			out = append(out, e)
		}
	}
	return out
}

// Empty says that nothing at all was written down.
func (d *Diary) Empty() bool { return len(d.kept.Entries()) == 0 }

// One is an entry by its number as a place has it, that of a new one among them.
func (d *Diary) One(id string) (record.Entry, bool) {
	no, _ := strconv.Atoi(id)
	return d.Numbered(no)
}

// Numbered is an entry by its number.
func (d *Diary) Numbered(no int) (record.Entry, bool) {
	if no == 0 {
		return record.Entry{}, false
	}
	if no == d.fresh.No {
		return d.fresh, true
	}
	all := d.kept.Entries()
	if i := slices.IndexFunc(all, func(e record.Entry) bool { return e.No == no }); i >= 0 {
		return all[i], true
	}
	return record.Entry{}, false
}

// Link is a page of the diary, of an entry where its number is not 0.
func (d *Diary) Link(view string, no int, with string) leaves.Link {
	at := leaves.Link{Subject: d.Subject, Place: leaves.Place{View: view, With: with}}
	if no > 0 {
		at.ID = strconv.Itoa(no)
	}
	return at
}

// Page is the page of an entry.
func (d *Diary) Page(e record.Entry) leaves.Link { return d.Link(d.SortOf(e.Sort).View, e.No, "") }

// Home is the page the diary opens on.
func (d *Diary) Home() leaves.Link { return leaves.Link{Subject: d.Subject} }

// place is where a slot of an entry stands.
func (d *Diary) place(e record.Entry, slot string) leaves.Link {
	if no, part, is := cutLine(slot); is {
		return d.lineAt(e, no, part)
	}
	return leaves.Link{Subject: d.Subject, Place: d.Place(e, slot)}
}

// Begin has a new entry of a sort on the screen. It is among those kept once something of it is entered.
func (d *Diary) Begin(sort string) leaves.Link {
	d.fresh = record.Entry{No: d.kept.Next(), Sort: sort, Day: d.Today()}
	return d.Page(d.fresh)
}

// Beginning is the act of Begin.
func (d *Diary) Beginning(sort string) leaves.Act {
	return leaves.Write(func() leaves.Link { return d.Begin(sort) })
}

// Add keeps a new entry of today; it answers it as it is kept.
func (d *Diary) Add(e record.Entry) record.Entry {
	e.No, e.Day = d.kept.Next(), d.Today()
	d.put(e)
	d.save(d.Page(e))
	return e
}

// Change keeps an entry as it is now, then goes to a page. It is among the kept ones whatever comes of
// writing it to the tablet, which is said where it cannot be.
func (d *Diary) Change(e record.Entry, to leaves.Link) leaves.Link {
	d.put(e)
	d.save(to)
	return to
}

// put has an entry among those kept; a new one with nothing in it stays apart from them.
func (d *Diary) put(e record.Entry) {
	if e.No == d.fresh.No {
		if e.Blank() {
			d.fresh = e
			return
		}
		d.fresh = record.Entry{}
	}
	d.kept.Put(e)
}

// save writes the entries; back is where the reader is.
func (d *Diary) save(back leaves.Link) {
	if _, saved := d.kept.Save(); !saved {
		d.trouble = d.notSaved(back)
	}
}

// Penned says that a subject has pages to write on.
func (d *Diary) Penned(of leaves.Subject) bool { return of == d.Subject }

// slotOf is what a box of an entry is known by.
func slotOf(e record.Entry, field string) string { return strconv.Itoa(e.No) + "/" + field }

// Put has other words in a box. Those of an entry that is gone are nobody's.
func (d *Diary) Put(slot string, w ink.Words) {
	no, field, _ := strings.Cut(slot, "/")
	if e, has := d.One(no); has {
		w.Strokes = ink.Settled(w.Strokes)
		d.put(e.Writing(field, w))
		d.wrote = d.place(e, field)
	}
}

// Keep saves what was put; it answers whether that went wrong.
func (d *Diary) Keep() (says bool) {
	if !d.kept.Unsaved() || d.trouble != nil {
		return false
	}
	d.save(d.wrote)
	return d.trouble != nil
}

// Entries are the entries as the desk finds their notes; Find leaves them out.
func (d *Diary) Entries() (out []leaves.Entry) {
	for _, e := range d.kept.Entries() {
		out = append(out, leaves.Entry{Name: d.Called(e), Key: key(e.No), Link: d.Page(e), Passing: true})
	}
	return out
}
