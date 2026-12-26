package loop_test

import (
	"testing"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit/small"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/writing"
)

// score is the act of a place on the diary's strip; tall is how tall that is.
const (
	score = writing.Own
	tall  = 200
)

// diaries are the small atlas's pages with a notebook of the app's own, which the
// question's button opens in place of a page.
type diaries struct {
	*pages
	scored, left int
}

// diary is its painter: the shared one with a place on its strip.
type diary struct{ writing.Drawer }

func (d diary) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	at := d.Drawer.Page(n, l)
	at.Spots = append(at.Spots, writing.Spot{Box: d.Geometry().Strip, Act: score})
	return at
}

func (p *diaries) Pad() *loop.Pad {
	if !p.asks {
		return nil
	}
	return &loop.Pad{
		Notebook: p.desk.Kit().Open("Diary", notebook.Place{
			Read: func() (ink.Book, error) { return ink.Book{}, nil }, Write: func(ink.Book) error { return nil },
		}),
		Drawer: func(l surface.Layout) writing.Drawer {
			w, g, fonts := p.painters.For(l), atlas.For(l), p.fonts
			of := writing.New(writing.For(g.Geometry, g.MenuControl).Under(tall, ink.Height, 0), fonts)
			return w.Writes(diary{of})
		},
		Own:  func(writing.Spot, *notebook.Notebook) writing.Then { p.scored++; return writing.Taken },
		Left: func() { p.left++; p.Leave() },
	}
}

// A tap may leave the app with a notebook of its own in place of a page: it is written in at
// once, its own places are the app's to answer and the page is back once it is left.
func TestANotebookOfTheAppsOwn(t *testing.T) {
	t.Parallel()
	var of *diaries
	r := runs(t, small.Open(), func(p *pages) loop.Pages { of = &diaries{pages: p}; return of })
	r.Does(planet, 2)
	r.Sees("page Planets 2")
	r.Does(ask, 0)
	r.Sees("notebook Diary, 0 strokes")
	r.Pens(score, 0)
	r.Sees("page Planets 2", "asks false")
	r.Does(ask, 0)
	r.Sees("notebook Diary")
	r.Screen.Close()
	testkit.Stopped(t, r.Done)
	if of.scored != 1 || of.left != 1 {
		t.Errorf("answered %d times, left %d times", of.scored, of.left)
	}
}
