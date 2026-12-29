// Package atlas is what every atlas's application shares: the desk that keeps
// what is showing, the bookmarks and the notebooks, finds things by name and
// words what stands round a page. What an app shows is its own: it tells the desk
// of its subjects through a Topic for each.
package atlas

import (
	"slices"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/ink"
)

// State is what an atlas remembers when it is closed.
type State[P any] struct {
	Bookmarks []P
	// Written are the keys of the notebooks, the latest first; Tools how the pen
	// was left.
	Written []string        `json:",omitempty"`
	Tools   *notebook.Tools `json:",omitempty"`
}

// Store keeps the state.
type Store[P any] interface {
	// Read is the state kept; the zero one when there is none.
	Read() (State[P], error)
	Write(State[P]) error
}

// Seam is what an app tells the desk.
type Seam[S Subject, P Page[S, P]] struct {
	// Page is what is showing, which the app's own desk holds.
	Page *P
	// Subjects are those with a tile on the front page, in the order of the tiles.
	Subjects []S
	// Topic is that of a subject, whose steps change Page; nil for the front
	// page. On is that of a page's own subject as if the page were showing.
	Topic func(S) Topic[P]
	On    func(P) Topic[P]
	// Called is a subject's name, for an app whose subjects do not say it themselves; nil for the others.
	Called func(S) string
	// NotFor is what each subject's part of About these figures ends with.
	NotFor string
}

// Desk is what is showing. Only the run loop uses it.
type Desk[S Subject, P Page[S, P]] struct {
	seam  Seam[S, P]
	store Store[P]
	log   logging.Logger
	marks []P

	things []Findable[P]
	others Names   // the further names, each a row of tied
	tied   []other // what each of those names
	names  Names
	within Names

	notebooks Notebooks
	kit       *notebook.Kit
	books     map[string]ink.Book // those read, by their keys
	wrote     []string            // the keys of the notebooks, the latest first
}

// Open is the desk on the front page with each subject as it first shows and the
// bookmarks. A state that cannot be read is logged and leaves none of them.
func Open[S Subject, P Page[S, P]](seam Seam[S, P], store Store[P], books Notebooks, log logging.Logger) *Desk[S, P] {
	st, err := store.Read()
	if err != nil {
		log.Printf("the bookmarks: %v", err)
	}
	d := &Desk[S, P]{seam: seam, store: store, log: log, notebooks: books, books: map[string]ink.Book{}, wrote: st.Written}
	d.kit = notebook.NewKit(st.Tools, func(notebook.Tools) { d.save() }, log)
	var none P
	*seam.Page = d.mended(none)
	for _, s := range seam.Subjects {
		d.things = append(d.things, seam.Topic(s).Entries()...)
	}
	for i, t := range d.things {
		d.names.Add(i, append([]string{t.Name}, t.Also...)...)
		d.within.Add(i, t.Within...)
		d.know(i, t.Further)
	}
	for _, m := range st.Bookmarks {
		if slices.Contains(seam.Subjects, m.Of()) {
			d.marks = append(d.marks, alone(d.mended(m)))
		}
	}
	return d
}

func (d *Desk[S, P]) save() error {
	tools := d.kit.Tools()
	err := d.store.Write(State[P]{Bookmarks: d.marks, Written: d.wrote, Tools: &tools})
	if err != nil {
		d.log.Printf("keeping the bookmarks: %v", err)
	}
	return err
}

// mended is p with what does not hold put back to the start in every subject.
func (d *Desk[S, P]) mended(p P) P {
	for _, s := range d.seam.Subjects {
		d.seam.Topic(s).Mend(&p)
	}
	return p
}

// alone is p with nothing of the subjects not showing.
func alone[S Subject, P Page[S, P]](p P) P {
	var none P
	return none.With(p)
}

// topic is that of the subject showing; nil on the front page.
func (d *Desk[S, P]) topic() Topic[P] { return d.seam.Topic(d.Page().Of()) }

// Page is what is showing.
func (d *Desk[S, P]) Page() P { return *d.seam.Page }

// Show goes to the page a subject opens on.
func (d *Desk[S, P]) Show(s S) {
	*d.seam.Page = d.Page().At(s)
	if t := d.topic(); t != nil {
		t.Enter()
	}
}

// Contents goes to the front page; ShowTile to the subject of a tile on it.
func (d *Desk[S, P]) Contents() {
	var front S
	d.Show(front)
}

func (d *Desk[S, P]) ShowTile(i int) { d.Show(d.seam.Subjects[i]) }

// First goes to the page that leads to the one showing: a list or the page its
// subject opens on.
func (d *Desk[S, P]) First() {
	if t := d.topic(); t != nil {
		t.Lead()
	}
}

// Inner reports whether another page of the subject leads to the one showing.
func (d *Desk[S, P]) Inner() bool {
	at := d.Page()
	d.First()
	first := d.Page()
	*d.seam.Page = at
	return first != at
}

// Move answers the arrows that go to what stands before and after what is
// showing: n is -1 or 1.
func (d *Desk[S, P]) Move(n int) {
	if t := d.topic(); t != nil {
		t.Step(n)
	}
}

// Article is the title of the article about what is showing; empty when there is
// none.
func (d *Desk[S, P]) Article() string {
	if t := d.topic(); t != nil {
		return t.Reading()
	}
	return ""
}

// Head is what stands round the page showing; nothing does on the front page.
func (d *Desk[S, P]) Head() Head {
	t := d.topic()
	if t == nil {
		return Head{}
	}
	return Head{Subject: int(d.Page().Of()), Title: t.Heading(), Kind: t.Basis(), Credit: t.Credits(), Inner: d.Inner(), Notes: d.NotesLabel()}
}

// Bookmarks are the pages kept, the latest first. Keeps is false on the front
// page, which is not one to keep.
func (d *Desk[S, P]) Bookmarks() (rows []Listed, keeps bool) {
	for i, m := range d.marks {
		rows = append(rows, Listed{At: i, Name: d.seam.On(m).Called(), Under: d.named(m.Of()), Removable: true})
	}
	return rows, d.topic() != nil
}

// named is what a subject is called.
func (d *Desk[S, P]) named(s S) string {
	if d.seam.Called != nil {
		return d.seam.Called(s)
	}
	return s.String()
}

// Keep bookmarks the page showing and says what came of it.
func (d *Desk[S, P]) Keep() string {
	before, mark := d.marks, alone(d.Page())
	d.marks = append([]P{mark}, slices.DeleteFunc(slices.Clone(d.marks), func(m P) bool { return m == mark })...)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return NoteKept
}

// Drop removes the bookmark in place i and says so when it cannot.
func (d *Desk[S, P]) Drop(i int) string {
	before := d.marks
	d.marks = slices.Delete(slices.Clone(d.marks), i, i+1)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return ""
}

// Return shows the bookmark in place i.
func (d *Desk[S, P]) Return(i int) { d.goTo(d.marks[i]) }

// goTo shows p with the other subjects as they were left.
func (d *Desk[S, P]) goTo(p P) { *d.seam.Page = d.Page().With(p) }

// Things are those of every subject's entries, in the order Find numbers them in.
func (d *Desk[S, P]) Things() []Findable[P] { return d.things }

// Find lists the things with a name's word starting with what was typed.
func (d *Desk[S, P]) Find(typed string) Search {
	s := Search{Typed: typed}
	for _, i := range d.names.Find(typed) {
		s.Rows = append(s.Rows, Listed{At: i, Name: d.things[i].Name, Under: d.things[i].Under})
	}
	s.Rows = d.led(d.told(typed, d.further(typed, s.Rows)))
	return s.Told()
}

// Look opens what a row of a search stands for.
func (d *Desk[S, P]) Look(at int) { d.goTo(d.things[at].Page) }

// Figures is the page About these figures for the subject showing: its sources,
// what they leave out and the conditions the figures hold for. The front page has
// every subject's.
func (d *Desk[S, P]) Figures() story.View {
	of := []S{d.Page().Of()}
	if d.topic() == nil {
		of = d.seam.Subjects
	}
	v := story.View{Title: FiguresName}
	for _, s := range of {
		heading, words := d.seam.Topic(s).Behind()
		v.Body = append(v.Body, story.Block{Text: heading, Heading: true})
		for _, w := range append(words, d.seam.NotFor) {
			v.Body = append(v.Body, story.Block{Text: w})
		}
	}
	return v
}
