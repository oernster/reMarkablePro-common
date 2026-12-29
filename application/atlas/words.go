package atlas

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/letters"
)

// What every atlas says.
const (
	NoteKept    = "This page is kept."
	NoteNotKept = "The bookmarks could not be saved."

	KeepLabel      = "Keep this page"
	BookmarksTitle = "Bookmarks"
	NoBookmarks    = "No pages are kept yet."
	FiguresName    = "About these figures"
	FindTitle      = "Find anything in the atlas"
	// NotesTitle heads the list of everything written; AllNotes is the button
	// that opens it.
	NotesTitle  = "Notes"
	AllNotes    = "Everything you wrote"
	LatestFirst = "Latest first"

	// NotKnown stands for a figure no source gives.
	NotKnown = "not known"
)

// Head is what stands round a page: its subject's number, its title, the word
// for its kind of figure and its credit. Inner is whether another page of its
// subject leads to it; Notes is what the control that opens them says, if any.
type Head struct {
	Subject             int
	Title, Kind, Credit string
	Inner               bool
	Notes               string
}

// Row is a figure with its name; Note is a smaller line beside the name, such as
// the form it is of. Short is the value with less said, for where the whole does
// not fit. One that is a Head names what the rows under it hold for: Label stands bold over
// Note, neither with a value.
type Row struct {
	Label, Note, Value, Short string
	Head                      bool
}

// Plain is a row with nothing beside its name.
func Plain(label, value string) Row { return Row{Label: label, Value: value, Short: value} }

// Group is figures that belong together under a heading.
type Group struct {
	Title string
	Rows  []Row
}

// Figures is the page of every figure of one thing. Back is what the button to
// its first page says and At what that button needs: the thing's number.
type Figures struct {
	Name, Symbol, Under string
	Groups              []Group
	Back                string
	At                  int
}

// Listed is a line of a list: At is what to open.
type Listed struct {
	At          int
	Name, Under string
	Removable   bool
}

// Search is what a search shows: a row for each thing found; None is said in
// their place when there are none. Title is an app's own name for it; empty for FindTitle. Ask is the
// article Wikipedia may then be asked for, for an app that offers it; Says is how that goes.
type Search struct {
	Title     string
	Typed     string
	Rows      []Listed
	None      string
	Ask, Says string
}

// InItsWords stands under a thing that was found in what is told of it and not by its name.
const InItsWords = "in its words"

// within is what stands under a thing found so.
func within(under string) string {
	if under == "" {
		return InItsWords
	}
	return under + "; " + InItsWords
}

// Told is s with what is said when it has found nothing.
func (s Search) Told() Search {
	if typed := strings.TrimSpace(s.Typed); typed != "" && len(s.Rows) == 0 {
		s.None = "Nothing here is called " + typed + "."
	}
	return s
}

// Written is a line of the list of notes: Strokes are those of its first page
// with any.
type Written struct {
	Name, Sort, Pages string
	Strokes           []ink.Stroke
}

// written is the line for a notebook of t.
func written(t Thing, b ink.Book) Written {
	w := Written{Name: t.Name, Sort: t.Sort, Pages: "1 page"}
	if n := b.Written(); n > 1 {
		w.Pages = fmt.Sprintf("%d pages", n)
	}
	w.Strokes = FirstWritten(b)
	return w
}

// FirstWritten are the strokes that show of the first page of b with any.
func FirstWritten(b ink.Book) (out []ink.Stroke) {
	for _, p := range b.Pages {
		if len(out) == 0 {
			p.Seen(func(s ink.Stroke) { out = append(out, s) })
		}
	}
	return out
}

// mostLetters is the longest a search may be.
const mostLetters = 24

// Entered is what has been typed once a key is tapped.
func Entered(typed, types string, deletes bool) string {
	return letters.Entered(typed, types, deletes, mostLetters)
}

// Count is a number with commas between its thousands.
func Count(n int) string { return figures.Decimal{Digits: int64(n)}.String() }
