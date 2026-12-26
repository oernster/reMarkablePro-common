package atlas

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
)

// Notebooks keeps the notebook of each thing by its key. Read answers one with
// no pages when none is kept; Write may be called beside the rest.
type Notebooks interface {
	Read(key string) (ink.Book, error)
	Write(key string, b ink.Book) error
	Remove(key string) error
	Names() []string
}

// noted is a thing written about with its page.
type noted[P any] struct {
	Thing
	page P
}

// matter is what the page showing is about; false for one about nothing alone.
func (d *Desk[S, P]) matter() (Thing, bool) {
	if t := d.topic(); t != nil {
		return t.Matter()
	}
	return Thing{}, false
}

// keyed is what a key is of; false for a key that is of nothing here, such as one
// of a later version.
func (d *Desk[S, P]) keyed(key string) (noted[P], bool) {
	is := func(p P) (noted[P], bool) {
		t, ok := d.seam.On(p).Matter()
		return noted[P]{t, p}, ok && t.Key == key
	}
	for _, s := range d.seam.Subjects {
		if t, finds := d.seam.Topic(s).(Keyed[P]); finds {
			if p, ok := t.Keyed(key); ok {
				if n, ok := is(p); ok {
					return n, true
				}
			}
		}
	}
	for _, e := range d.things {
		if n, ok := is(e.Page); ok {
			return n, true
		}
	}
	return noted[P]{}, false
}

// book reads the notebook of a key once, until it is written in again.
func (d *Desk[S, P]) book(key string) ink.Book {
	b, known := d.books[key]
	if !known {
		var err error
		if b, err = d.notebooks.Read(key); err != nil {
			d.log.Printf("reading a notebook: %v", err)
		}
		d.books[key] = b
	}
	return b
}

// NotesLabel is the control that opens the notebook of what is showing, with how
// many pages are written in it; empty where there is nothing to write in, so that
// no control is there to tap.
func (d *Desk[S, P]) NotesLabel() string {
	t, ok := d.matter()
	if !ok {
		return ""
	}
	if n := d.book(t.Key).Written(); n > 0 {
		return fmt.Sprintf("%s %d", NotesTitle, n)
	}
	return NotesTitle
}

// HasNotes reports whether anything is written.
func (d *Desk[S, P]) HasNotes() bool { return len(d.notes()) > 0 }

// Write opens the notebook of what is showing; nil for a page about nothing
// alone, which has no control for it. Wrote is called when it is left.
func (d *Desk[S, P]) Write() *notebook.Notebook {
	t, ok := d.matter()
	if !ok {
		return nil
	}
	return d.kit.Open(t.Name, notebook.Place{
		Read:  func() (ink.Book, error) { return d.notebooks.Read(t.Key) },
		Write: func(b ink.Book) error { return d.notebooks.Write(t.Key, b) },
	})
}

// Kit is what the notebooks share, for those an app keeps itself.
func (d *Desk[S, P]) Kit() *notebook.Kit { return d.kit }

// Wrote puts what is showing at the head of the list of notes, when it has any.
func (d *Desk[S, P]) Wrote() {
	t, ok := d.matter()
	if !ok {
		return
	}
	d.forget(t.Key)
	if d.book(t.Key).Written() > 0 {
		d.wrote = append([]string{t.Key}, d.wrote...)
	}
	d.save()
}

// Unwrite removes the notebook of a key, as when the entry of a journal that it
// was about is removed: nothing the desk read of it before is left. One that
// cannot be removed stays listed.
func (d *Desk[S, P]) Unwrite(key string) error {
	if err := d.notebooks.Remove(key); err != nil {
		return err
	}
	d.forget(key)
	d.save()
	return nil
}

// forget drops what was read of a notebook and its place in the list.
func (d *Desk[S, P]) forget(key string) {
	delete(d.books, key)
	d.wrote = slices.DeleteFunc(d.wrote, func(k string) bool { return k == key })
}

// notes are the things written about, the latest first; those whose place in the
// order was lost follow by name.
func (d *Desk[S, P]) notes() (out []noted[P]) {
	at := func(key string) int {
		if i := slices.Index(d.wrote, key); i >= 0 {
			return i
		}
		return len(d.wrote)
	}
	keys := d.notebooks.Names()
	slices.SortFunc(keys, func(a, b string) int { return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(a, b)) })
	for _, key := range keys {
		if t, ok := d.keyed(key); ok && d.book(key).Written() > 0 {
			out = append(out, t)
		}
	}
	return out
}

// Notes are everything written, the latest first.
func (d *Desk[S, P]) Notes() (out []Written) {
	for _, t := range d.notes() {
		out = append(out, written(t.Thing, d.book(t.Key)))
	}
	return out
}

// OpenNotes goes to the page that the line i of the list is about.
func (d *Desk[S, P]) OpenNotes(i int) { d.goTo(d.notes()[i].page) }
