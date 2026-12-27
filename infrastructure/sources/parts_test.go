package sources

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/pace"
)

// Every part is done in its order or one alone; the first fault stops it with the name of its
// part; one that is none is answered with those there are.
func TestThePartsOfACommand(t *testing.T) {
	t.Parallel()
	fault := errors.New("not there")
	part := func(name string, err error) Part {
		return Part{name, func(context.Context) (string, error) { return name + " done", err }}
	}
	run := func(only string, parts ...Part) (told []string, err error) {
		err = Run(context.Background(), parts, only, func(s string) { told = append(told, s) })
		return told, err
	}
	if told, err := run("", part("words", nil), part("pictures", nil)); err != nil || !slices.Equal(told, []string{"words done", "pictures done"}) {
		t.Error(told, err)
	}
	if told, err := run("pictures", part("words", fault), part("pictures", nil)); err != nil || !slices.Equal(told, []string{"pictures done"}) {
		t.Error(told, err)
	}
	if told, err := run("", part("words", fault), part("pictures", nil)); !errors.Is(err, fault) || !strings.HasPrefix(err.Error(), "words") || told != nil {
		t.Error(told, err)
	}
	if _, err := run("none", part("words", nil), part("pictures", nil)); err == nil || !strings.Contains(err.Error(), "words, pictures") {
		t.Error(err)
	}
}

// What was asked once is had again with no site asked; nothing else is had then.
func TestAStillClientAsksNoSite(t *testing.T) {
	t.Parallel()
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		_, _ = w.Write([]byte("clocks"))
	}))
	t.Cleanup(srv.Close)
	folder := t.TempDir()
	open := Clients{Folder: folder, Paced: pace.New(http.DefaultTransport, pace.Rules{Limit: time.Minute}, pace.SystemClock{}, "a test")}
	still := Clients{Folder: folder, Still: true}
	for _, c := range []Clients{open, open, still} {
		if body, err := (Asked{Client: c.For(""), Most: 100}).Bytes(context.Background(), srv.URL); err != nil || string(body) != "clocks" {
			t.Errorf("%q, %v", body, err)
		}
	}
	if _, err := (Asked{Client: still.For(""), Most: 100}).Bytes(context.Background(), srv.URL+"/other"); err == nil || asked != 1 {
		t.Errorf("%d were asked, %v", asked, err)
	}
}

func TestSentences(t *testing.T) {
	t.Parallel()
	if n := Sentences(map[string]passage.Passage{"a": {Sentences: []string{"One.", "Two."}}, "b": {Sentences: []string{"Three."}}}); n != 3 {
		t.Error(n)
	}
}
