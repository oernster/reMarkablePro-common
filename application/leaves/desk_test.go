package leaves_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	. "remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit/sample"
)

type tablet struct {
	set   testkit.Kept[dials.Set]
	state testkit.Kept[atlas.State[Page]]
	books testkit.Notebooks[string]
	log   testkit.Log
}

func (t *tablet) open() *Desk { return Open(sample.Book{}, &t.set, &t.state, &t.books, &t.log) }

func thing(id string) Link { return At(sample.Things, sample.Thing, id) }

func title(d *Desk) string {
	l, _ := d.Leaf()
	return l.Title
}

// The front page is no leaf; a tile opens its subject and that leads on and back.
func TestGoingAbout(t *testing.T) {
	t.Parallel()
	d := (&tablet{}).open()
	if _, inner := d.Leaf(); inner || d.Front().Heading == "" {
		t.Error("the front page is a leaf")
	}
	d.ShowTile(2)
	if got := title(d); got != "Laboratory" {
		t.Errorf("the last tile opens %q", got)
	}
	d.Do(To(thing("7")))
	if h := d.Head(); h.Title != "Thing 7" || h.Kind == "" || h.Credit == "" || h.Notes == "" || d.Article() != "Thing 7" {
		t.Errorf("the thing's page is headed %+v", h)
	}
	d.Do(Act{})
	d.Move(1) // the arrows of a leaf say where they go
	if got := title(d); got != "Thing 7" {
		t.Errorf("nothing leads to %q", got)
	}
	d.First()
	d.TurnTo(12)
	if got := d.Page(); got != (Page{Link{Subject: sample.Things, Place: Place{From: 12}}}) {
		t.Errorf("the list shows %+v", got)
	}
	if d.TurnTo(-4); d.Page().From != 0 {
		t.Error("a list starts before its first row")
	}
	if got := sample.Things.String(); got != "1" {
		t.Errorf("the first subject is %q", got)
	}
}

// Dials are kept as they are turned, those that hang on them put right; they are put back together.
func TestDials(t *testing.T) {
	t.Parallel()
	var on tablet
	d := on.open()
	d.ShowTile(2)
	d.Do(Turn(1, sample.Water))
	if on.set.State[sample.Water] != 500 || on.set.State[sample.Sugar] != 500 {
		t.Errorf("the water was turned: %v", on.set.State)
	}
	d.Do(Put(Preset{Dial: sample.Sugar, To: 100}))
	if on.set.State[sample.Water] != 100 {
		t.Errorf("the sugar was put lower: %v", on.set.State)
	}
	if d := on.open(); d.Front().Heading == "" {
		t.Error("the desk does not open again")
	}
	d.Do(Reset(sample.Water, sample.Sugar))
	if len(on.set.State) != 0 {
		t.Errorf("after the reset %v is kept", on.set.State)
	}
	on.set.Err = errors.New("no room")
	d.Do(Turn(1, sample.Sugar))
	if l, _ := d.Leaf(); !on.log.Says("no room") || l.Wide[0].Blocks[0].(Settings).Rows[0][0].Value != "500 g" {
		t.Error("a dial that cannot be kept is not told of")
	}
	on.open()
	if !on.log.Says("the settings") {
		t.Error("settings that cannot be read are not told")
	}
}

// A bookmark is called what its page is, under its subject's name; one of a page that is gone opens the
// subject.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	var on tablet
	d := on.open()
	d.Do(To(thing("7")))
	d.Keep()
	d.Do(To(At(sample.Things, sample.Told, "")))
	d.Keep()
	rows, _ := d.Bookmarks()
	if len(rows) != 2 || rows[1].Name != "The Thing 7" || !strings.HasPrefix(rows[1].Under, "Things") || rows[0].Name != "How it is told" {
		t.Fatalf("the bookmarks are %+v", rows)
	}
	d.Return(1)
	if got := title(d); got != "Thing 7" {
		t.Errorf("the bookmark opens %q", got)
	}
	on.state.State.Bookmarks[0].ID, on.state.State.Bookmarks[0].View = "gone", sample.Thing
	d = on.open()
	d.Return(0)
	if got := title(d); got != "Things" {
		t.Errorf("a bookmark of nothing opens %q", got)
	}
}

// Find finds the things of every subject; what is written about one leads back to it.
func TestFindAndNotes(t *testing.T) {
	t.Parallel()
	var on tablet
	d := on.open()
	if of := d.Find("item"); len(of.Rows) != sample.Listed {
		t.Errorf("%d are found by their other name", len(of.Rows))
	}
	d.Look(d.Find("thing 12").Rows[0].At)
	if got := title(d); got != "Thing 12" {
		t.Errorf("the search opens %q", got)
	}
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	gone, _ := on.books.Read("thing/12")
	if err := on.books.Write("thing/none", gone); err != nil {
		t.Fatal(err)
	}
	d = on.open()
	if of := d.Notes(); len(of) != 1 || of[0].Name != "Thing 12" {
		t.Errorf("what is written is listed as %+v", of)
	}
	if of := d.Figures(); of.Title == "" {
		t.Error("the front page tells of no subject")
	}
	d.ShowTile(1)
	if of := d.Figures(); of.Title == "" {
		t.Error("nothing tells what is behind the figures")
	}
}

// A page that is of no one thing is found by its title.
func TestPagesAreFoundByTheirTitles(t *testing.T) {
	t.Parallel()
	b := sample.Book{}
	at := At(sample.Things, "", "")
	page, has := b.Leaf(at, dials.Set{})
	of := PagesOf(b, sample.Things, "")
	if !has || len(of) != 1 || of[0].Name != page.Title || of[0].Link != at || of[0].Under != "a page of "+b.Subjects()[sample.Things-1] {
		t.Errorf("they are %+v", of)
	}
}
