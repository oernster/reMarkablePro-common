package atlas_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	. "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit/small"
)

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

func listed(rows []Listed) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Name+", "+r.Under)
	}
	return strings.Join(out, "; ")
}

// Every start shows the front page; a tile leads to its subject's first page and
// that to the others.
func TestGoingAbout(t *testing.T) {
	t.Parallel()
	d := small.Open()
	same(t, "the first page", d.Page().Subject, small.Front)
	same(t, "nothing round it", d.Head(), Head{})
	same(t, "no article", d.Article(), "")
	d.Move(1)
	d.First()
	same(t, "nowhere to go from it", d.Page(), small.Page{})
	d.ShowTile(0)
	same(t, "a list is led to by nothing", d.Inner(), false)
	d.Move(1)
	same(t, "the first planet", d.Head(), Head{int(small.Planets), "Planets", "Measured", "By nobody.", true, "Notes"})
	d.Move(-1)
	same(t, "none before it", d.Article(), "Mercury")
	d.First()
	same(t, "the list again", d.Page(), small.Page{Subject: small.Planets})
	d.Show(small.Tides)
	same(t, "no notes about nothing alone", d.Head().Notes, "")
	d.Contents()
	same(t, "the front page", d.Page().Subject, small.Front)
}

// Bookmarks are listed the latest first, once each, show their page with the other
// subjects as they were left and can be removed.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := small.Open()
	if rows, keeps := d.Bookmarks(); len(rows) != 0 || keeps {
		t.Error("the front page can be kept")
	}
	d.Show(small.Planets)
	d.Move(2)
	same(t, "keeping", d.Keep(), NoteKept)
	d.Show(small.Tides)
	d.Keep()
	d.Return(1)
	d.Keep()
	rows, keeps := d.Bookmarks()
	same(t, "those kept", listed(rows), "The planet Venus, Planets; The tides, Tides")
	same(t, "a page can be kept", keeps && rows[0].Removable, true)

	again := small.Reopen(d.Kept, d.Books)
	again.Return(0)
	same(t, "after a restart", again.Page(), small.Page{Subject: small.Planets, Planet: 2})
	same(t, "removing", again.Drop(0), "")
	again.Kept.Err = testkit.ErrDown
	same(t, "one that cannot be removed", again.Drop(0), NoteNotKept)
	same(t, "one that cannot be kept", again.Keep(), NoteNotKept)
	rows, _ = again.Bookmarks()
	same(t, "nothing changed", listed(rows), "The tides, Tides")
	same(t, "the log", again.Log.Says("keeping the bookmarks: "+testkit.ErrDown.Error()), true)
}

// What cannot be read is logged; what does not hold is mended or left out.
func TestAStateThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	d := small.Reopen(&testkit.Kept[State[small.Page]]{Err: testkit.ErrDown}, &testkit.Notebooks[string]{})
	same(t, "the log", d.Log.Says("the bookmarks: "+testkit.ErrDown.Error()), true)
	d = small.Open(small.Page{Subject: 9}, small.Page{}, small.Page{Subject: small.Planets, Planet: 40, High: true})
	rows, _ := d.Bookmarks()
	same(t, "one is left", len(rows), 1)
	d.Return(0)
	same(t, "it is mended", d.Page(), small.Page{Subject: small.Planets})
}

// The state's file is one name for each part, those not used left out.
func TestTheStatesNames(t *testing.T) {
	t.Parallel()
	const kept = `{"Bookmarks":[{"Subject":1,"Planet":2,"High":false}],"Written":["planet-2"],"Tools":{"Tool":0,"Pen":0,"Thickness":1,"Lighter":1,"Hue":0,"HighlighterHue":6,"Rubber":1}}`
	var st State[small.Page]
	if err := json.Unmarshal([]byte(kept), &st); err != nil {
		t.Fatal(err)
	}
	again, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "as it was", string(again), kept)
	bare, _ := json.Marshal(State[small.Page]{})
	same(t, "with nothing kept", string(bare), `{"Bookmarks":null}`)
}

// A name's word finds it, as does another name of its own; each is found once.
func TestFind(t *testing.T) {
	t.Parallel()
	d := small.Open()
	same(t, "the things", len(d.Things()), 3)
	same(t, "a start", listed(d.Find("ve").Rows), "Venus, Planet")
	same(t, "another name", listed(d.Find("no 1").Rows), "Mercury, Planet")
	same(t, "nothing typed", d.Find("").None, "")
	s := d.Find("pluto ")
	same(t, "none", s.None, "Nothing here is called pluto.")
	d.Look(d.Find("earth").Rows[0].At)
	same(t, "opening it", d.Article(), "Earth")
	var n Names
	n.Add(7, "Ruby", "Rubies")
	same(t, "one row for two names", len(n.Find("rub")), 1)
	same(t, "typing", Entered("1", "4", false)+Entered("14", "", true), "141")
}

// Each subject says what stands behind it and what it is not for; the front page
// has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := small.Open()
	read := func() string {
		v := d.Figures()
		same(t, "its title", v.Title, FiguresName)
		var out []string
		for _, b := range v.Body {
			out = append(out, b.Text)
		}
		return strings.Join(out, " / ")
	}
	const planet, tide = "Planets: measured / From afar. / Not for sailing.", "Tides: worked out / Not for sailing."
	same(t, "both", read(), planet+" / "+tide)
	d.Show(small.Tides)
	same(t, "one", read(), tide)
}

// A topic that lacks a method must not compile: a desk's method of the same name
// would stand in for it and ask the topic again without end.
func TestATopicsNamesAreNoneOfTheDesks(t *testing.T) {
	t.Parallel()
	topic, desk := reflect.TypeFor[Topic[small.Page]](), reflect.TypeFor[*Desk[small.Subject, small.Page]]()
	for i := range topic.NumMethod() {
		if name := topic.Method(i).Name; hasMethod(desk, name) {
			t.Errorf("both have %s", name)
		}
	}
}

func hasMethod(of reflect.Type, name string) bool {
	_, ok := of.MethodByName(name)
	return ok
}

func TestWords(t *testing.T) {
	t.Parallel()
	same(t, "a row", Plain("Hardness", "7"), Row{Label: "Hardness", Value: "7", Short: "7"})
	same(t, "a count", Count(12345), "12,345")
}

// A bookmark stands under what its subject is called, where that is not what the subject says itself.
func TestWhatASubjectIsCalled(t *testing.T) {
	t.Parallel()
	kept := &testkit.Kept[State[small.Page]]{State: State[small.Page]{Bookmarks: []small.Page{{Subject: small.Tides}}}}
	d := small.Named(kept, &testkit.Notebooks[string]{}, func(small.Subject) string { return "The sea" })
	if rows, _ := d.Bookmarks(); len(rows) != 1 || rows[0].Under != "The sea" {
		t.Errorf("the bookmarks are %+v", rows)
	}
}
