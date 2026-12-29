package leafkit

import (
	"maps"
	"regexp"
	"slices"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
)

// Walk is an app to go through without drawing a page of it, which an application's own tests do. Least is
// how many pages there must be at the least, so that a way that was lost is seen.
type Walk struct {
	Book  leaves.Book
	Least int
	// Single is as a Crawl has it.
	Single bool
}

// hue is what a colour is written as; pure are those the panel shows well.
var (
	hue  = regexp.MustCompile("^[0-9a-f]{6}$")
	pure = []string{leaves.Black, leaves.White, leaves.Grey, leaves.Red, leaves.Orange, leaves.Yellow, leaves.Green, leaves.Cyan, leaves.Blue, leaves.Purple}
)

// Everywhere goes to every page that a tap leads to, each dial of it at its least and its most as well: it
// must be there, told by somebody and drawn in pure hues; each subject has things to find and somebody
// behind it.
func (w Walk) Everywhere(t *testing.T) {
	t.Parallel()
	b := w.Book
	w.behind(t)
	seen := map[string]bool{}
	var next []state
	add := func(to []state) {
		for _, s := range to {
			if key := s.String(); s.at.Subject != 0 && !seen[key] {
				seen[key] = true
				next = append(next, s)
			}
		}
	}
	rack := b.Rack()
	add(w.follow(rack, state{}, Of(b.Front()).Acts))
	for i := range b.Subjects() {
		of := leaves.Subject(i + 1)
		add([]state{{leaves.At(of, "", ""), dials.Set{}}})
		for _, e := range b.Entries(of) {
			add([]state{{e.Link, dials.Set{}}})
		}
	}
	for len(next) > 0 {
		s := next[0]
		next = next[1:]
		of, has := b.Leaf(s.at, s.set)
		if !has {
			t.Errorf("%v leads nowhere", s.at)
			continue
		}
		if of.Credit == "" || of.Title == "" || of.Kind == "" {
			t.Errorf("%v: called %q, of the kind %q, credited to %q", s.at, of.Title, of.Kind, of.Credit)
		}
		read := Of(of)
		for _, word := range read.Words {
			if hue.MatchString(word) && !slices.Contains(pure, word) {
				t.Errorf("%v is drawn in %s", s.at, word)
			}
		}
		add(w.follow(rack, s, read.Acts))
		if each := min(of.Listing.Wide, of.Listing.Tall); each > 0 && s.at.From+each < of.Listing.Rows {
			later := s
			later.at.From += each
			add([]state{later})
		}
	}
	if len(seen) < w.Least {
		t.Errorf("only %d pages were come to, not %d", len(seen), w.Least)
	}
	t.Logf("%d pages", len(seen))
}

// behind holds each subject to having things to find and somebody whose they are. One that the reader writes
// has nothing to find until something is written.
func (w Walk) behind(t *testing.T) {
	for i, name := range w.Book.Subjects() {
		if of := leaves.Subject(i + 1); len(w.Book.Entries(of)) == 0 && !written(w.Book, of) || len(w.Book.Behind(of)) == 0 {
			t.Errorf("%s: nothing to find or nobody behind it", name)
		}
	}
}

// written says that a subject is the reader's own to write.
func written(b leaves.Book, of leaves.Subject) bool {
	own, is := b.(leaves.Jotter)
	return is && own.Penned(of)
}

// follow is where the acts of a page lead. One dial turned is enough: all of them would be endless.
func (w Walk) follow(rack dials.Rack, from state, acts []leaves.Act) (to []state) {
	for _, a := range acts {
		if w.Single && more(from.set, a) {
			continue
		}
		set := maps.Clone(from.set)
		if a.Kind == leaves.Goes && a.Link != from.at {
			set = dials.Set{}
		}
		for _, s := range a.Sets {
			set = w.Book.Settled(rack.With(set, s.Dial, s.To), s.Dial)
		}
		switch {
		case a.Kind == leaves.Goes:
			to = append(to, state{a.Link, set})
		case len(a.Sets) > 0:
			to = append(to, state{from.at, set})
		}
		if len(from.set) > 0 {
			continue
		}
		for _, dial := range a.Dials {
			for _, v := range []int{rack[dial].Least, rack[dial].Most} {
				to = append(to, state{from.at, w.Book.Settled(rack.With(dials.Set{}, dial, v), dial)})
			}
		}
	}
	return to
}
