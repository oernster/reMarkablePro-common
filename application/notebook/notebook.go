// Package notebook is pages written by hand as an app uses them: the tools in
// hand, what the pen does with each, what can be undone, the pages and layers
// and saving beside the writing.
package notebook

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
)

// What a notebook says.
const (
	NotRead = "The old pages are unreadable; they are kept."
	NotKept = "Not saved yet. Done twice leaves it unsaved."

	RemovePageAsk = "Remove this page and its ink?"
	RemovePageYes = "Remove the page"
	DropLayerAsk  = "Delete this layer and its ink?"
	DropLayerYes  = "Delete the layer"

	pageForm  = "Page %d of %d"
	layerForm = "Layer %d"
)

// Kit is what the notebooks of an app share: the tools in hand and what was
// copied, which is kept while the app is open.
type Kit struct {
	tools     Tools
	clipboard []ink.Stroke
	keep      func(Tools)
	log       logging.Logger
}

// NewKit is a kit with the tools left in hand before; nil or tools there are
// none of give the first ones. keep is told of each change.
func NewKit(left *Tools, keep func(Tools), log logging.Logger) *Kit {
	k := &Kit{tools: firstTools, keep: keep, log: log}
	if left != nil && left.valid() {
		k.tools = *left
	}
	return k
}

// Tools are those in hand.
func (k *Kit) Tools() Tools { return k.tools }

// Place is where one notebook is kept. Read answers one with no pages when none
// is; Write may be called beside the rest.
type Place struct {
	Read  func() (ink.Book, error)
	Write func(ink.Book) error
}

// Open opens the notebook kept at a place under its title, a new one when none
// is there or it cannot be read.
func (k *Kit) Open(title string, at Place) *Notebook {
	n := &Notebook{Title: title, kit: k, place: at}
	var err error
	if n.book, err = at.Read(); err != nil {
		k.log.Printf("reading a notebook: %v", err)
		n.book, n.note = ink.Book{}, NotRead
	}
	if len(n.book.Pages) == 0 {
		n.book = ink.NewBook()
	}
	return n
}

// Jot opens a box holding strokes to be written in by hand. It has a pen of its
// own; what is in it is kept by whoever opened it.
func (k *Kit) Jot(strokes []ink.Stroke) *Notebook {
	return &Notebook{kit: k, jots: true, book: ink.Book{Pages: []ink.Page{ink.Clean(ink.Plain).Written(strokes...)}}}
}

// mostUndone is how many changes can be undone.
const mostUndone = 200

// step is a notebook as it was before a change, with where the change was.
type step struct {
	book ink.Book
	box  ink.Box
}

// Notebook is handwritten pages open to be written in. Only the run loop uses
// it.
type Notebook struct {
	Title string

	kit   *Kit
	jots  bool // it is a box, which has a pen of its own
	place Place
	book  ink.Book
	note  string

	past, next []step
	// version counts the changes; sent and kept are the versions last given
	// to be saved and saved.
	version, sent, kept int

	hand   hand
	picked []int // the strokes selected, on the layer written on
}

// Strokes are those of the layer written on, the one being drawn last.
func (n *Notebook) Strokes() []ink.Stroke {
	all := n.Page().Layer().Strokes
	if s, drawing := n.Drawing(); drawing {
		return append(slices.Clone(all), s)
	}
	return all
}

// Page is the page showing.
func (n *Notebook) Page() ink.Page { return n.book.Page() }

// Where says which page is showing; At and Pages count them.
func (n *Notebook) Where() string { return fmt.Sprintf(pageForm, n.book.At+1, len(n.book.Pages)) }
func (n *Notebook) At() int       { return n.book.At }
func (n *Notebook) Pages() int    { return len(n.book.Pages) }

// Note is what the reader has to know, if anything.
func (n *Notebook) Note() string { return n.note }

// Tell puts something of the app's own in the note's place, until the notebook is next saved
// or fails to be.
func (n *Notebook) Tell(note string) { n.note = note }

// Tools are those in hand.
func (n *Notebook) Tools() Tools {
	if n.jots {
		return firstTools
	}
	return n.kit.tools
}

// LayerName is what a layer is called.
func LayerName(at int) string { return fmt.Sprintf(layerForm, at+1) }

// did notes that the book was changed from before in box.
func (n *Notebook) did(before ink.Book, box ink.Box) {
	n.past = append(n.past, step{before, box})
	if len(n.past) > mostUndone {
		n.past = n.past[1:]
	}
	n.next = nil
	n.version++
}

// changes puts another page in place of the one showing.
func (n *Notebook) changes(p ink.Page, box ink.Box) {
	before := n.book
	n.book = n.book.With(p)
	n.did(before, box)
}

// CanUndo and CanRedo report whether there is anything to.
func (n *Notebook) CanUndo() bool { return len(n.past) > 0 }
func (n *Notebook) CanRedo() bool { return len(n.next) > 0 }

// Undo takes the last change back and Redo makes it again; each answers where
// the page is now different.
func (n *Notebook) Undo() ink.Box { return n.steps(&n.past, &n.next) }
func (n *Notebook) Redo() ink.Box { return n.steps(&n.next, &n.past) }

func (n *Notebook) steps(from, to *[]step) ink.Box {
	last := len(*from) - 1
	if last < 0 || n.hand.does != nothing {
		return ink.Box{}
	}
	s := (*from)[last]
	*from = (*from)[:last]
	*to = append(*to, step{n.book, s.box})
	if n.book.At != s.book.At || len(n.book.Pages) != len(s.book.Pages) {
		s.box = ink.Whole
	}
	n.book, n.picked = s.book, nil
	n.version++
	return s.box
}

// Turn shows another page.
func (n *Notebook) Turn(to int) {
	n.book.At, n.picked = to, nil
	n.version++
}

// AddPage adds a page after the one showing and RemovePage takes that one out.
func (n *Notebook) AddPage()    { n.pages(n.book.Longer()) }
func (n *Notebook) RemovePage() { n.pages(n.book.Shorter()) }

func (n *Notebook) pages(b ink.Book) {
	before := n.book
	n.book, n.picked = b, nil
	n.did(before, ink.Whole)
}

// LayerDoes is what can be done with the layer written on.
type LayerDoes int

const (
	LayerAdd LayerDoes = iota
	LayerUp
	LayerDown
	LayerMerge
	LayerDrop
)

// LayerCan reports whether it can be done.
func (n *Notebook) LayerCan(what LayerDoes) bool {
	p := n.Page()
	switch what {
	case LayerAdd:
		return len(p.Layers) < ink.MostLayers
	case LayerUp:
		return p.Moves(1)
	case LayerDown, LayerMerge:
		return p.Moves(-1)
	}
	return true
}

// Layer does it, when it can be done.
func (n *Notebook) Layer(what LayerDoes) {
	if !n.LayerCan(what) {
		return
	}
	n.picked = nil
	p := n.Page()
	switch what {
	case LayerAdd:
		p = p.Added()
	case LayerUp:
		p = p.Moved(1)
	case LayerDown:
		p = p.Moved(-1)
	case LayerMerge:
		p = p.Merged()
	case LayerDrop:
		p = p.Dropped()
	}
	n.changes(p, ink.Whole)
}

// OnLayer writes on another layer; HideLayer hides one or shows it again.
func (n *Notebook) OnLayer(at int) {
	p := n.Page()
	p.On, n.picked = at, nil
	n.changes(p, ink.Whole)
}

func (n *Notebook) HideLayer(at int) {
	n.picked = nil
	n.changes(n.Page().Hides(at), ink.Whole)
}

// Rule rules the page.
func (n *Notebook) Rule(p ink.Paper) {
	page := n.Page()
	page.Paper = p
	n.changes(page, ink.Whole)
}

// Empty rubs out the whole page.
func (n *Notebook) Empty() {
	n.picked = nil
	if !n.Page().Blank() {
		n.changes(n.Page().Emptied(), ink.Whole)
	}
}

// Unsaved reports whether there is anything to save.
func (n *Notebook) Unsaved() bool { return n.version != n.kept }

// Saving is the work of saving the notebook as it is now, which may be done
// beside the writing; Saved is then told how it went.
func (n *Notebook) Saving() func() error {
	n.sent = n.version
	book, write := n.book, n.place.Write
	return func() error { return write(book) }
}

// Saved notes how saving went. It reports whether what the reader has to know
// has changed.
func (n *Notebook) Saved(err error) (says bool) {
	was := n.note
	if err != nil {
		n.kit.log.Printf("saving a notebook: %v", err)
		n.note = NotKept
	} else {
		n.kept, n.note = n.sent, ""
	}
	return n.note != was
}
