package loop_test

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/atlaskit/small"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"
)

// The small atlas's own acts.
const (
	planet atlas.Act = atlas.Own + iota // the planet
	ask                                 // a question over the page
	broken                              // a page that cannot be drawn
)

const fault = "The small atlas hit a problem"

// own is the small atlas's painter; painter is that with its frames saying what was
// drawn.
type own struct{ *atlas.Painter }

type painter struct {
	own
	atlaskit.Saying
}

// pages are those of the small atlas: a tile or a button for each thing to do.
type pages struct {
	desk     *small.Desk
	painters loop.Painters[painter]
	fonts    *canvas.Fonts
	page     int
	asks     bool
	broken   bool
}

func (p *pages) Page(l surface.Layout, says string) atlas.Drawn {
	if p.broken {
		panic("paint bug")
	}
	w, at := p.painters.For(l), p.desk.Page()
	s := w.Headed("The planets")
	for i, act := range []struct {
		act atlas.Act
		at  int
	}{{atlas.Open, 0}, {planet, 2}, {ask, 0}, {broken, 0}, {atlas.Turn, 1}, {atlas.Back, 0}, {atlas.Read, 0}, {atlas.Move, 1}, {atlas.Behind, 0}} {
		const top, step, tall = 200, 100, 80
		s.Press(screens.Rect(atlas.Margin, top+i*step, atlas.SideRoom, tall), act.act, act.at, "Go")
	}
	return w.Said(s.Finish(p.desk.Head()), "page %v %d, list %d, asks %v: %s", at.Subject, at.Planet, p.page, p.asks, says)
}

func (p *pages) Tap(_ surface.Layout, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case planet:
		p.desk.Show(small.Planets)
		p.desk.Move(s.At)
	case ask:
		p.asks = true
	case broken:
		p.broken = true
	}
}

// Drag moves the list along by drags to the left, which stand in for a map's.
func (p *pages) Drag(_ surface.Layout, d surface.Drag) bool {
	if d.By().X >= 0 {
		return false
	}
	p.page++
	return true
}

func (p *pages) Turn(page int) { p.page = page }
func (p *pages) Leave()        { p.page, p.asks = 0, false }

// rig is the small atlas running.
type rig struct {
	*atlaskit.Rig
	desk *small.Desk
}

func running(t *testing.T, desk *small.Desk) rig {
	t.Helper()
	return runs(t, desk, func(p *pages) loop.Pages { return p })
}

// runs is running with its pages as an app has them.
func runs(t *testing.T, desk *small.Desk, as func(*pages) loop.Pages) rig {
	t.Helper()
	r := atlaskit.NewRig(t)
	of := func(l surface.Layout) painter {
		p := atlas.New(atlas.For(l), r.Fonts, screens.About{Title: "Small"}, atlas.Firsts{Control: map[int]atlas.Control{int(small.Planets): atlas.ToList}})
		return painter{own{p}, atlaskit.Says(p, r.Places)}
	}
	painters := loop.Painters[painter]{Landscape: of(surface.Landscape), Portrait: of(surface.Portrait)}
	r.Runs(loop.New(r.Tablet(), loop.Atlas{
		Fault: fault, Desk: desk, Pages: as(&pages{desk: desk, painters: painters, fonts: r.Fonts}),
		Painter: func(l surface.Layout) loop.Painter { return painters.For(l) },
	}))
	r.Sees("page  0")
	return rig{r, desk}
}

// onVenus is the small atlas running on the page of a planet.
func onVenus(t *testing.T) rig {
	t.Helper()
	r := running(t, small.Open())
	r.Does(planet, 2)
	r.Sees("page Planets 2, list 0")
	return r
}

var letters = atlas.For(surface.Portrait).Lists.Keys

// The tiles, the controls along the foot and an app's own acts lead about; Back
// goes out of a question.
func TestGoingAbout(t *testing.T) {
	t.Parallel()
	r := running(t, small.Open())
	r.Does(atlas.Open, 0)
	r.Sees("page Planets 0")
	r.Does(planet, 2)
	r.Sees("page Planets 2")
	r.Does(atlas.Move, 1)
	r.Sees("page Planets 3")
	r.Does(atlas.Turn, 1)
	r.Sees("list 1")
	r.Does(atlas.Move, 1)
	r.Sees("page Planets 3, list 0") // the next thing opens at its first page
	r.Does(ask, 0)
	r.Sees("asks true")
	r.Does(atlas.Back, 0)
	r.Sees("page Planets 3, list 0, asks false")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("page Planets 0, list -1") // where the planet last looked at is
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("page  0, list 0")
	r.Screen.Tap(image.Pt(1, 1)) // nothing is there
	r.Does(planet, 2)
	r.Sees("page Planets 2")
}

// A drag moves what a page has to move; any other is a tap where it lifted, as is one
// over what is no page.
func TestDrags(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Screen.Drag(surface.Drag{From: image.Pt(500, 9), To: image.Pt(100, 9)})
	r.Sees("page Planets 2, list 1")
	at := func(act atlas.Act, i int) image.Point { b := r.Box(act, i); return b.Min.Add(b.Size().Div(2)) }
	r.Screen.Drag(surface.Drag{To: at(atlas.Move, 1)})
	r.Sees("page Planets 3")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 0")
	r.Screen.Drag(surface.Drag{From: image.Pt(1600, 9), To: at(atlas.Keep, 0)})
	r.Sees("bookmarks 1")
}

// The search is typed, turned with the tablet and opens what it found.
func TestFinding(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees(`find ""`)
	r.Types(letters, "no")
	r.Key(letters, "", keys.Space)
	r.Sees(`find "no "`, "Mercury, Venus, Earth")
	r.Screen.Turn(t, surface.Landscape)
	if f := r.Sees(`find "no "`); f.Layout != surface.Landscape {
		t.Error("it was not drawn turned")
	}
	r.Screen.Turn(t, surface.Portrait)
	r.Sees(`find "no "`)
	r.Key(letters, "", keys.Delete)
	r.Sees(`find "no"`)
	r.Does(atlas.Look, 2)
	r.Sees("page Planets 3")
}

// A page kept is said to be and is there after a restart; one that cannot be
// removed is said to stay.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 0, page 0, keeps true")
	r.Does(atlas.Keep, 0)
	r.Sees("bookmarks 1", "This page is kept.")
	r.Does(atlas.Back, 0)
	r.Sees("page Planets 2")
	r.Menu(atlas.MenuClose)
	testkit.Stopped(t, r.Done)
	if !r.Log.Says("closed from the menu") {
		t.Error("the log does not say why it closed")
	}

	again := running(t, small.Reopen(r.desk.Kept, r.desk.Books))
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 1", "keeps false")
	again.Does(atlas.Bookmark, 0)
	again.Sees("page Planets 2")
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 1")
	again.desk.Kept.Err = testkit.ErrDown
	again.Does(atlas.Remove, 0)
	again.Sees("bookmarks 1", "could not be saved")
}

// A notebook is written in until it is left; the list of them leads back to it. A
// tablet closed over one ends the run.
func TestNotes(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Does(atlas.Go, atlas.NavNotes)
	r.Sees("notebook Venus, 0 strokes")
	r.Screen.Stroke(surface.Plain, image.Pt(400, 600), image.Pt(700, 900))
	testkit.Eventually(t, "it is written", func() bool { return r.desk.Books.Writes() > 0 })
	r.Pens(writing.Finish, 0)
	r.Sees("page Planets 2")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("notes true")
	r.Does(atlas.AllNotes, 0)
	r.Sees("notes Venus, page 0")
	r.Does(atlas.OpenNotes, 0)
	r.Sees("notebook Venus, 1 strokes")
	r.Screen.Close()
	testkit.Stopped(t, r.Done)
}

// The corner menu's figures go back to it, as About does.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	at := atlas.For(surface.Portrait)
	r.Menu(atlas.MenuFigures)
	r.Sees("licence About these figures")
	r.Screen.TapIn(at.StoryBack)
	r.Sees("menu over page Planets 2")
	r.Screen.TapIn(at.Menu[atlas.MenuAbout])
	r.Sees("about")
	r.Screen.TapIn(at.AboutBack)
	r.Sees("menu")
	r.Screen.TapIn(at.Menu[atlas.MenuBack])
	r.Sees("page Planets 2")
}

// A tablet turned while the menu is open has the page under it turned too; the page alone
// is not shown first.
func TestTheMenuTurnsWithItsPage(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Does(atlas.Menu, 0)
	r.Sees("menu over page Planets 2")
	r.Screen.TurnsMenu(t, surface.Landscape, "page Planets 2")
	r.Screen.TapIn(atlas.For(surface.Landscape).Menu[atlas.MenuBack])
	r.Sees("page Planets 2")
}

// A page's own button to its figures goes back to that page as it was; a tablet closed
// over them ends the run.
func TestAPagesOwnWayToItsFigures(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Does(atlas.Turn, 1)
	r.Sees("page Planets 2, list 1")
	r.Does(atlas.Behind, 0)
	r.Sees("licence About these figures")
	r.Screen.TapIn(atlas.For(surface.Portrait).StoryBack)
	r.Sees("page Planets 2, list 1")
	r.Does(atlas.Behind, 0)
	r.Sees("licence About these figures")
	r.Screen.Close()
	testkit.Stopped(t, r.Done)
}

// A page that cannot be drawn says so; the log has the reason and the menu stays.
func TestAFault(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Does(broken, 0)
	r.Sees("message " + fault + ": paint bug")
	if !r.Log.Says("panic: paint bug") {
		t.Error("the log does not say what failed")
	}
	r.Does(atlas.Menu, 0)
	r.Sees("menu over message " + fault)
}

// An article is asked for by a tap only, opens, turns with the tablet and opens
// again with the network off.
func TestReading(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	if n := r.Web.Requests(); n != 0 {
		t.Errorf("%d requests before anything was asked for", n)
	}
	r.Does(atlas.Read, 0)
	r.Sees("article Venus 0/")
	r.Whole("Venus")
	r.Does(atlas.Turn, 1)
	r.Sees("article Venus 1/")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("article Venus")
	r.Does(atlas.Back, 0)
	r.Sees("page Planets 2")
	r.Web.Set(func(w *testkit.Web) { w.Err = testkit.ErrDown })
	asked := r.Web.Requests()
	r.Does(atlas.Read, 0)
	r.Sees("article Venus")
	if n := r.Web.Requests(); n != asked {
		t.Errorf("%d requests for an article that is kept", n-asked)
	}
}

// Why an article cannot be had is said until the next tap; one that comes once the
// reader has gone on does not open.
func TestArticlesThatDoNotCome(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	for err, says := range map[error]string{testkit.ErrDown: reader.SaysOffline, reading.ErrRefused: reader.SaysRefused, reading.ErrNoArticle: reader.SaysNone} {
		r.Web.Set(func(w *testkit.Web) { w.Err = err })
		r.Does(atlas.Read, 0)
		r.Sees("page Planets 2", says)
	}
	held := make(chan struct{})
	r.Web.Set(func(w *testkit.Web) { w.Err, w.Held = nil, held })
	r.Does(atlas.Read, 0)
	r.Sees(reader.SaysFetching)
	r.Does(atlas.Move, 1)
	if f := r.Sees("page Planets 3"); strings.Contains(f.Kind, reader.SaysFetching) {
		t.Error("the next page still says it")
	}
	r.Does(atlas.Read, 0)
	r.Sees(reader.SaysFetching)
	close(held)
	r.Sees("article Earth")
}

// A panic beside the loop is said on the screen, as is one in reading what is kept.
func TestReadingFaults(t *testing.T) {
	t.Parallel()
	r := onVenus(t)
	r.Web.Set(func(w *testkit.Web) { w.Boom = true })
	r.Does(atlas.Read, 0)
	r.Sees("message "+fault, "web bug")
	r.Web.Set(func(w *testkit.Web) { w.Boom = false })
	r.Does(atlas.Menu, 0)
	r.Sees("menu")
	r.Screen.TapIn(atlas.For(surface.Portrait).Menu[atlas.MenuBack])
	r.Sees("page Planets 2")
	r.Lib.Boom("Venus")
	r.Does(atlas.Read, 0)
	r.Sees("message " + fault)
}
