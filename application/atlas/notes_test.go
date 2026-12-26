package atlas_test

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit/small"
)

// writes puts one stroke in the notebook of what is showing.
func writes(t *testing.T, d *small.Desk) {
	t.Helper()
	n := d.Write()
	if n == nil {
		t.Fatal("there is no notebook here")
	}
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	work := n.Saving()
	if work == nil {
		t.Fatal("nothing is to be kept")
	}
	n.Saved(work())
	d.Wrote()
}

func written(d *small.Desk) string {
	var out []string
	for _, w := range d.Notes() {
		out = append(out, w.Name+", "+w.Sort+", "+w.Pages)
	}
	return strings.Join(out, "; ")
}

// Each thing has its notebook; the list has the latest first and is so after a
// restart. A thing with no entry is found by its key.
func TestNotes(t *testing.T) {
	t.Parallel()
	d := small.Open()
	same(t, "none yet", d.HasNotes(), false)
	if d.Write() != nil {
		t.Error("the front page has a notebook")
	}
	d.Wrote()
	same(t, "nothing kept for it", len(d.Kept.State.Written), 0)
	d.Look(0)
	same(t, "the control", d.NotesLabel(), "Notes")
	d.Wrote()
	same(t, "a notebook left empty", d.HasNotes(), false)
	writes(t, d)
	same(t, "with a page", d.NotesLabel(), "Notes 1")
	d.Now = small.Page{Subject: small.Tides, High: true}
	writes(t, d)
	const all = "High water, Tide, 1 page; Mercury, Planet, 1 page"
	same(t, "all", written(d), all)
	same(t, "its writing", len(d.Notes()[0].Strokes), 1)
	same(t, "the tools an app's own notebooks have", d.Kit().Tools(), d.Write().Tools())

	again := small.Reopen(d.Kept, d.Books)
	same(t, "after a restart", written(again), all)
	again.OpenNotes(1)
	same(t, "the page it is about", again.Article(), "Mercury")

	d.Kept.State.Written = nil
	d.Kept.State.Bookmarks = nil
	same(t, "with the order lost", written(small.Reopen(d.Kept, d.Books)), "Mercury, Planet, 1 page; High water, Tide, 1 page")
}

// A notebook of something not here stays unlisted; one that cannot be read is
// logged; one of several pages says so.
func TestNotesOfOtherSorts(t *testing.T) {
	t.Parallel()
	d := small.Open()
	d.Look(0)
	writes(t, d)
	b, _ := d.Books.Read("planet-1")
	b.Pages = append(b.Pages, b.Pages[0])
	for _, key := range []string{"planet-1", "planet-9", "tides-of-old", "comet"} {
		if err := d.Books.Write(key, b); err != nil {
			t.Fatal(err)
		}
	}
	d.Wrote()
	same(t, "those of something", written(d), "Mercury, Planet, 2 pages")
	d.Books.Set(testkit.ErrDown, nil, nil)
	d.Move(1)
	same(t, "one that cannot be read", d.NotesLabel(), "Notes")
	same(t, "the log", d.Log.Says("reading a notebook"), true)
}

// A notebook removed is gone from the list and from its thing at once, though
// both had read it; one that cannot be removed stays.
func TestANotebookIsRemoved(t *testing.T) {
	t.Parallel()
	d := small.Open()
	for i := range 2 {
		d.Look(i)
		writes(t, d)
	}
	same(t, "both", written(d), "Venus, Planet, 1 page; Mercury, Planet, 1 page")
	d.Books.Set(nil, nil, testkit.ErrDown)
	same(t, "one that stays", d.Unwrite("planet-2"), testkit.ErrDown)
	same(t, "still there", d.NotesLabel(), "Notes 1")
	d.Books.Set(nil, nil, nil)
	same(t, "one that goes", d.Unwrite("planet-2"), nil)
	same(t, "the control", d.NotesLabel(), "Notes")
	same(t, "the list", written(d), "Mercury, Planet, 1 page")
	same(t, "what is kept of it", strings.Join(d.Kept.State.Written, " "), "planet-1")
}

// The pen is found as it was left.
func TestThePenIsKept(t *testing.T) {
	t.Parallel()
	d := small.Open()
	d.Look(0)
	n := d.Write()
	n.Take(n.Tools().WithThickness(ink.Thick))
	again := small.Reopen(d.Kept, d.Books)
	again.Look(0)
	same(t, "the pen after a restart", again.Write().Tools(), n.Tools())
	same(t, "it was kept", *d.Kept.State.Tools, n.Tools())
}
