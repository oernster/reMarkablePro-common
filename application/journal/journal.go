// Package journal is a journal of dated entries, each with a notebook of its
// own if one is written: kept, changed, removed and copied as a table. What an
// entry says is the app's own.
package journal

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
)

// What a journal says of what came of something.
const (
	NoteSaved     = "Saved in the journal."
	NoteRemoved   = "Removed from the journal."
	NoteFuture    = "Not saved: that date is later than today."
	NoteNotKept   = "Not saved: it could not be written."
	NoteNotRead   = "The old journal is unreadable; it is kept."
	NoteCopied    = "A copy is at %s"
	NoteNotCopied = "The copy could not be written."
)

// Entry is what a journal has to know of an app's own entries, of type E.
type Entry[E any] interface {
	// Number tells entries apart, a later one having the higher; 0 is one not
	// kept yet. Numbered is the entry with its number set.
	Number() int
	Numbered(n int) E
	On() dates.Date
}

// Store keeps the entries. Read answers none when there is no journal.
type Store[E any] interface {
	Read() ([]E, error)
	Write([]E) error
}

// Notebooks are those of the entries by their numbers. Highest is the highest
// number a notebook has been kept for.
type Notebooks interface {
	Remove(number int) error
	Highest() int
}

// Copier writes a copy of a journal as a table and answers where it is.
type Copier interface {
	Copy(rows [][]string) (path string, err error)
}

// Journal is the entries kept. Only the run loop uses it.
type Journal[E Entry[E]] struct {
	store   Store[E]
	books   Notebooks
	log     logging.Logger
	entries []E // the latest first
	lost    bool
}

// Open is the journal as it was left. One that cannot be read is logged and
// starts afresh; Lost says so.
func Open[E Entry[E]](store Store[E], books Notebooks, log logging.Logger) *Journal[E] {
	j := &Journal[E]{store: store, books: books, log: log}
	var err error
	if j.entries, err = store.Read(); err != nil {
		log.Printf("the journal: %v", err)
		j.entries, j.lost = nil, true
	}
	latestFirst(j.entries)
	return j
}

func latestFirst[E Entry[E]](all []E) {
	slices.SortFunc(all, func(a, b E) int {
		return cmp.Or(b.On().Compare(a.On()), cmp.Compare(b.Number(), a.Number()))
	})
}

// Entries are those kept, the latest first. They are the journal's own.
func (j *Journal[E]) Entries() []E { return j.entries }

// Lost says that the journal kept before could not be read, until another is
// kept.
func (j *Journal[E]) Lost() bool { return j.lost }

func (j *Journal[E]) place(number int) int {
	return slices.IndexFunc(j.entries, func(e E) bool { return e.Number() == number })
}

// Keep keeps an entry, a new one when its number is 0, else in place of the one
// it was; when it cannot the journal stays as it was. It answers the entry as it
// was kept and what to tell the reader. A new one never takes the number of a
// notebook left by another.
func (j *Journal[E]) Keep(e E, today dates.Date) (kept E, note string, saved bool) {
	if e.On().After(today) {
		return e, NoteFuture, false
	}
	all := slices.Clone(j.entries)
	if e.Number() == 0 {
		highest := j.books.Highest()
		for _, o := range all {
			highest = max(highest, o.Number())
		}
		e = e.Numbered(highest + 1)
		all = append(all, e)
	} else {
		all[j.place(e.Number())] = e
	}
	note, saved = j.write(all, NoteSaved)
	return e, note, saved
}

// Remove takes an entry out with its notebook.
func (j *Journal[E]) Remove(e E) (note string, removed bool) {
	i := j.place(e.Number())
	note, removed = j.write(slices.Delete(slices.Clone(j.entries), i, i+1), NoteRemoved)
	if removed {
		if err := j.books.Remove(e.Number()); err != nil {
			j.log.Printf("removing a notebook: %v", err)
		}
	}
	return note, removed
}

func (j *Journal[E]) write(all []E, note string) (string, bool) {
	latestFirst(all)
	if err := j.store.Write(all); err != nil {
		j.log.Printf("saving the journal: %v", err)
		return NoteNotKept, false
	}
	j.entries, j.lost = all, false
	return note, true
}

// Copy writes rows, which the app words, with to and answers what to tell the
// reader.
func (j *Journal[E]) Copy(to Copier, rows [][]string) (note string) {
	path, err := to.Copy(rows)
	if err != nil {
		j.log.Printf("copying the journal: %v", err)
		return NoteNotCopied
	}
	return fmt.Sprintf(NoteCopied, path)
}
