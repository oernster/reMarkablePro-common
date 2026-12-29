package leafkit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
)

// Reader goes through the pages an app lets its reader write on, tap by tap, without drawing one. Each step
// that cannot be done ends the test.
type Reader struct {
	testing.TB
	Book leaves.Book
	At   leaves.Link
	Set  dials.Set
}

// Leaf is the page the reader is on.
func (r *Reader) Leaf() leaves.Leaf {
	r.Helper()
	of, has := r.Book.Leaf(r.At, r.Set)
	if !has {
		r.Fatalf("%v is no page", r.At)
	}
	return of
}

// Do does what a tap asks for.
func (r *Reader) Do(a leaves.Act) {
	r.Helper()
	switch a.Kind {
	case leaves.Goes:
		r.At = a.Link
	case leaves.Writes:
		r.At = a.Do()
	default:
		r.Fatalf("on %v a tap does nothing", r.At)
	}
}

// Offers says that the page has something of that name to tap.
func (r *Reader) Offers(name string) bool {
	r.Helper()
	return named(r.Leaf())[name].Does()
}

// Tap taps, one after another, what has those names: buttons, rows and the names of boxes to type in.
func (r *Reader) Tap(names ...string) *Reader {
	r.Helper()
	for _, name := range names {
		acts := named(r.Leaf())
		if !acts[name].Does() {
			var has []string
			for n, a := range acts {
				if a.Does() {
					has = append(has, n)
				}
			}
			slices.Sort(has)
			r.Fatalf("on %v there is no %q to tap among %q", r.At, name, has)
		}
		r.Do(acts[name])
	}
	return r
}

// Types empties what is being entered, enters some words with the keys of the page and sets them.
func (r *Reader) Types(words string) *Reader {
	r.Helper()
	const longest = 100
	for range longest {
		_, deletes := r.board()
		r.Do(deletes)
	}
	for _, c := range words {
		types, _ := r.board()
		r.Do(types(string(c)))
	}
	return r.Tap("Set it")
}

func (r *Reader) board() (types func(string) leaves.Act, deletes leaves.Act) {
	r.Helper()
	for _, b := range blocks(r.Leaf()) {
		switch b := b.(type) {
		case leaves.Keys:
			return b.Types, b.Deletes
		case leaves.Pad:
			return b.Types, b.Deletes
		}
	}
	r.Fatalf("%v has no keys", r.At)
	return nil, leaves.Act{}
}

// Rates taps a rating, 0 for none.
func (r *Reader) Rates(n int) *Reader {
	r.Helper()
	for _, b := range blocks(r.Leaf()) {
		if of, is := b.(leaves.Rating); is {
			r.Do(of.Give(n))
			return r
		}
	}
	r.Fatalf("%v has no rating", r.At)
	return r
}

// Writes puts words in the box of that name, as the pen does.
func (r *Reader) Writes(box string, w ink.Words) *Reader {
	r.Helper()
	for _, p := range r.Leaf().Pens() {
		if p.Label == box {
			of := r.Book.(leaves.Jotter)
			of.Put(p.Slot, w)
			of.Keep()
			return r
		}
	}
	r.Fatalf("%v has no box %q", r.At, box)
	return r
}

// Sees holds the page to saying each of some words.
func (r *Reader) Sees(words ...string) *Reader {
	r.Helper()
	says := Of(r.Leaf()).Says()
	for _, w := range words {
		if !strings.Contains(says, w) {
			r.Errorf("%v does not say %q but %q", r.At, w, says)
		}
	}
	return r
}

// Misses holds the page to saying none of some words.
func (r *Reader) Misses(words ...string) *Reader {
	r.Helper()
	says := Of(r.Leaf()).Says()
	for _, w := range words {
		if strings.Contains(says, w) {
			r.Errorf("%v says %q", r.At, w)
		}
	}
	return r
}

// blocks are those of a page as one layout has them, those within others too.
func blocks(of leaves.Leaf) []leaves.Block {
	var out []leaves.Block
	var add func([]leaves.Column)
	add = func(columns []leaves.Column) {
		for _, c := range columns {
			for _, b := range c.Blocks {
				out = append(out, b)
				if s, is := b.(leaves.Split); is {
					add(s.Parts)
				}
			}
		}
	}
	add(of.Wide)
	return out
}

// named are the acts of a page by the names of what does them: of two alike it is the first.
func named(of leaves.Leaf) map[string]leaves.Act {
	out := map[string]leaves.Act{}
	add := func(name string, a leaves.Act) {
		if !out[name].Does() {
			out[name] = a
		}
	}
	for _, b := range blocks(of) {
		switch b := b.(type) {
		case leaves.Pen:
			add(b.Label, b.Type)
			add("Clear "+b.Label, b.Clear)
		case leaves.Lines:
			for _, row := range b.Rows {
				add(row.Label, row.Act)
			}
		case leaves.Items:
			for _, row := range b.Rows {
				add(row.Name, row.Act)
			}
		case leaves.Entries:
			for _, row := range b.Rows {
				add(row.Name.Typed, row.Act)
			}
		case leaves.Table:
			for i, row := range b.Rows {
				if i < len(b.Acts) {
					add(row[0], b.Acts[i])
				}
			}
		case leaves.Settings:
			for _, rows := range b.Rows {
				for _, s := range rows {
					add(s.Label+" down", s.Less)
					add(s.Label+" up", s.More)
				}
			}
		}
	}
	for label, a := range Of(of).Ways {
		add(label, a)
	}
	return out
}
