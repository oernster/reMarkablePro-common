package reader

import (
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/testkit"
)

type fetching struct {
	*Fetcher
	web   *testkit.Web
	lib   *testkit.Library
	log   *testkit.Log
	holds *testkit.Holds
}

func newFetching() fetching {
	r := fetching{web: testkit.NewWeb(), lib: testkit.NewLibrary(), log: &testkit.Log{}, holds: &testkit.Holds{}}
	r.Fetcher = NewFetcher(reading.Stock{Source: r.web, Library: r.lib, Pictures: r.web, Log: r.log}, r.holds.Hold, r.log)
	return r
}

func TestAnArticleIsFetchedWithItsPictures(t *testing.T) {
	t.Parallel()
	f := newFetching()
	f.Ask(t.Context(), "Ash")
	if f.Says("Ash") != SaysFetching || f.Says("Elm") != "" {
		t.Errorf("says %q of Ash and %q of Elm", f.Says("Ash"), f.Says("Elm"))
	}
	f.Forget() // under way, so it is still said
	f.Ask(t.Context(), "Ash")
	if f.Says("Ash") != SaysFetching {
		t.Error("the article under way was forgotten")
	}
	if got := f.Took(<-f.Fetched()); got != Ready || f.Says("Ash") != "" || !f.lib.Has("Ash") {
		t.Errorf("outcome %v, says %q", got, f.Says("Ash"))
	}
	last := testkit.PictureLink("Ash" + testkit.LastPicture)
	testkit.Eventually(t, "the last picture", func() bool { return f.web.Has(last) })
	testkit.Eventually(t, "the tablet let go", func() bool { return f.holds.Held() == 0 })
}

func TestAnArticleThatCannotBeHadSaysWhy(t *testing.T) {
	t.Parallel()
	for want, err := range map[string]error{SaysOffline: testkit.ErrDown, SaysNone: reading.ErrNoArticle, SaysRefused: reading.ErrRefused} {
		f := newFetching()
		f.web.Set(func(w *testkit.Web) { w.Err = err })
		f.Ask(t.Context(), "Ash")
		if got := f.Took(<-f.Fetched()); got != Failed || f.Says("Ash") != want || !f.log.Says("Ash") {
			t.Errorf("%v: outcome %v, says %q", err, got, f.Says("Ash"))
		}
		if f.Forget(); f.Says("Ash") != "" {
			t.Error("a failure forgotten is still said")
		}
	}
}

// An article that came and could not be saved never blames the network.
func TestAnArticleThatCannotBeSavedSaysSo(t *testing.T) {
	t.Parallel()
	f := newFetching()
	f.lib.Fill(testkit.ErrDown)
	f.Ask(t.Context(), "Ash")
	if got := f.Took(<-f.Fetched()); got != Failed || f.Says("Ash") != reading.SaysNotKept {
		t.Errorf("outcome %v, says %q", got, f.Says("Ash"))
	}
}

func TestAnArticleGivenUpChangesNothing(t *testing.T) {
	t.Parallel()
	f := newFetching()
	f.Ask(t.Context(), "Ash")
	if got := f.Took(Fetched{Title: "Elm"}); got != Stale || f.Says("Ash") != SaysFetching {
		t.Errorf("outcome %v, says %q", got, f.Says("Ash"))
	}
	f.web.Set(func(w *testkit.Web) { w.Boom = true })
	f.Ask(t.Context(), "Oak")
	for {
		got := <-f.Fetched()
		if got.Title != "Oak" {
			continue
		}
		if out := f.Took(got); out != Faulted || got.Fault == "" || f.Says("Oak") != "" {
			t.Errorf("outcome %v, fault %q", out, got.Fault)
		}
		return
	}
}
