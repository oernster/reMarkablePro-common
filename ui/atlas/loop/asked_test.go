package loop_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/atlaskit/small"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
)

// vainly is the small atlas running in an app that offers Wikipedia, on a search that finds nothing.
func vainly(t *testing.T) rig {
	t.Helper()
	r, desk := atlaskit.NewRig(t), small.Open()
	of := func(l surface.Layout) painter {
		p := atlas.New(atlas.For(l), r.Fonts, screens.About{Title: "Small"}, atlas.Firsts{})
		return painter{own{p}, atlaskit.Says(p, r.Places)}
	}
	painters := loop.Painters[painter]{Landscape: of(surface.Landscape), Portrait: of(surface.Portrait)}
	r.Runs(loop.New(r.Tablet(), loop.Atlas{
		Fault: fault, Asks: true, Desk: desk, Pages: &pages{desk: desk, painters: painters, fonts: r.Fonts},
		Painter: func(l surface.Layout) loop.Painter { return painters.For(l) },
	}))
	r.Sees("page  0")
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees(`find ""`)
	r.Types(letters, "zz")
	r.Key(letters, "z", keys.Typing)
	r.Sees(`find "zzz"`, "Nothing here is called zzz.")
	return rig{r, desk}
}

// What the search finds nothing for is asked of Wikipedia by a tap only; its article opens.
func TestAskingWikipedia(t *testing.T) {
	t.Parallel()
	r := vainly(t)
	if n := r.Web.Requests(); n != 0 {
		t.Errorf("%d requests before the tap", n)
	}
	r.Does(atlas.Ask, 0)
	r.Sees("article Zzz")
}

// Why it cannot be had is said and what was typed is kept; one that comes once more letters are typed or
// the search is left does not open.
func TestAskingInVain(t *testing.T) {
	t.Parallel()
	r := vainly(t)
	for err, says := range map[error]string{testkit.ErrDown: reader.SaysOffline, reading.ErrRefused: reader.SaysRefused, reading.ErrNoArticle: reader.SaysNone} {
		r.Web.Set(func(w *testkit.Web) { w.Err = err })
		r.Does(atlas.Ask, 0)
		r.Sees(`find "zzz"`, says)
	}
	held := make(chan struct{})
	r.Web.Set(func(w *testkit.Web) { w.Err, w.Held = nil, held })
	r.Does(atlas.Ask, 0)
	r.Sees(reader.SaysFetching)
	r.Key(letters, "q", keys.Typing)
	if f := r.Sees(`find "zzzq"`); strings.Contains(f.Kind, reader.SaysFetching) {
		t.Error("another search still says it")
	}
	r.Does(atlas.Back, 0)
	r.Sees("page  0")
	close(held)
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees(`find ""`)
}
