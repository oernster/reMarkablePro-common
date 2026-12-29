// Package leafkit holds the pages of an app of leaves to their rules: it goes everywhere that a tap leads
// and looks at every page it comes to in both layouts. Only test files may import it.
package leafkit

import (
	"fmt"
	"image"
	"maps"
	"runtime"
	"slices"
	"sync"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"
)

// Crawl is an app to go through. Kinds are what may stand over its pages; Least how many pages there
// must be at the least, so that a way that was lost is seen.
type Crawl struct {
	Book  leaves.Book
	Name  string // of the app
	Motto string
	Kinds []string
	Least int
	// Fronts are the front pages of other days, each of which must hold its words as well.
	Fronts []leaves.Front
	// Only keeps to the pages of one subject, for a second crawl over other words of the reader's; 0 is all.
	Only leaves.Subject
	// Leaves says which pages are left out, where they are others over again; nil leaves out none.
	Leaves func(leaves.Link) bool
	// Single has a button that sets dials followed only where no other dial was set, for an app whose choices
	// would be endless together; its own test must try those that belong together.
	Single bool
}

// Grey stands for every photograph.
var Grey = atlas.Pictures{Read: testkit.Picture, Log: &testkit.Log{}}

// Desk is the book's desk with some dials set, keeping them in kept.
func Desk(book leaves.Book, kept *testkit.Kept[dials.Set]) *leaves.Desk {
	return leaves.Open(book, kept, &testkit.Kept[worded.State[leaves.Page]]{}, &testkit.Notebooks[string]{}, &testkit.Log{})
}

// state is a page with the dials that were set on it.
type state struct {
	at  leaves.Link
	set dials.Set
}

func (s state) String() string { return fmt.Sprint(s.at, s.set) }

// found is every state that was come to, each looked at once.
type found struct {
	mu    sync.Mutex
	more  *sync.Cond
	seen  map[string]bool
	todo  []state
	doing int
}

// next is a state nobody has looked at; false once there can be no more.
func (f *found) next() (state, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for len(f.todo) == 0 && f.doing > 0 {
		f.more.Wait()
	}
	if len(f.todo) == 0 {
		f.more.Broadcast()
		return state{}, false
	}
	last := len(f.todo) - 1
	s := f.todo[last]
	f.todo, f.doing = f.todo[:last], f.doing+1
	return s, true
}

// did ends looking at a state that leads to others.
func (f *found) did(to []state) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range to {
		if name := s.String(); !f.seen[name] {
			f.seen[name] = true
			f.todo = append(f.todo, s)
		}
	}
	f.doing--
	f.more.Broadcast()
}

// Everywhere goes through the whole app: each page in each layout must hold its words, with no place to
// tap over another, no empty frame and nothing that leads to nowhere or to where the reader is.
func (c Crawl) Everywhere(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		t.Run(string(l), func(t *testing.T) {
			t.Parallel()
			all := &found{seen: map[string]bool{}}
			all.more = sync.NewCond(&all.mu)
			all.doing = 1
			all.did(c.starts())
			var work sync.WaitGroup
			for range max(1, runtime.NumCPU()/2) {
				work.Add(1)
				go func() {
					defer work.Done()
					c.walk(t, l, all)
				}()
			}
			work.Wait()
			c.fronts(t, l)
			if len(all.seen) < c.Least {
				t.Errorf("only %d pages were come to, not %d", len(all.seen), c.Least)
			}
			t.Logf("%d pages", len(all.seen))
		})
	}
}

// starts are the pages that the crawl sets out from: the front page, each subject and all that Find finds.
func (c Crawl) starts() (out []state) {
	if c.Only == 0 {
		out = append(out, state{set: dials.Set{}})
	}
	for i := range c.Book.Subjects() {
		of := leaves.Subject(i + 1)
		if c.Only != 0 && c.Only != of {
			continue
		}
		out = append(out, state{at: leaves.At(of, "", ""), set: dials.Set{}})
		for _, e := range c.Book.Entries(of) {
			out = append(out, state{at: e.Link, set: dials.Set{}})
		}
	}
	return out
}

// fronts holds the front pages of other days to their rules.
func (c Crawl) fronts(t *testing.T, l surface.Layout) {
	p, f := c.drawer(t, l)
	for _, of := range c.Fronts {
		what, drawn := "the front page with "+of.Name, p.Front(of)
		f.Boxes(what, drawn.Drawn)
		f.Fits(what, drawn.Drawn)
	}
}

func (c Crawl) drawer(t *testing.T, l surface.Layout) (*leaf.Painter, atlaskit.Fit) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Error(err)
	}
	return leaf.New(l, fonts, screens.About{Title: c.Name}, c.Motto, Grey), atlaskit.Fit{T: t, Fonts: fonts}
}

// walk looks at states until there are none.
func (c Crawl) walk(t *testing.T, l surface.Layout, all *found) {
	p, f := c.drawer(t, l)
	for {
		s, more := all.next()
		if !more {
			return
		}
		all.did(c.look(f, p, s))
	}
}

// look holds a page to its rules; it answers where its places lead.
func (c Crawl) look(f atlaskit.Fit, p *leaf.Painter, s state) (to []state) {
	open := func(set dials.Set) (*leaves.Desk, *testkit.Kept[dials.Set]) {
		kept := &testkit.Kept[dials.Set]{State: maps.Clone(set)}
		d := Desk(c.Book, kept)
		d.Do(leaves.To(s.at))
		return d, kept
	}
	d, _ := open(s.set)
	what := s.String()
	if s.at.Subject != 0 {
		of, has := d.Leaf()
		if !has {
			f.Errorf("%s: there is no such page", what)
			return nil
		}
		c.headed(f, what, of)
	}
	says := atlaskit.Coming[len(what)%len(atlaskit.Coming)]
	drawn := leaf.Shown(d, p, says)
	var turned []leaves.Act
	for i, act := range acts(drawn) {
		if act.Kind == leaves.Writes { // the app's own tests do those: here they would change it for every page
			continue
		}
		if act.Kind == leaves.Turns {
			turned = append(turned, act)
			continue
		}
		if c.Single && more(s.set, act) {
			continue
		}
		d, kept := open(s.set)
		leaf.Answer(d, act)
		next := state{d.Page().Link, maps.Clone(kept.State)}
		if next.at != s.at && !sameList(next.at, s.at) { // the dials set elsewhere would make every page many
			next.set = dials.Set{}
			for _, p := range act.Sets {
				next.set = c.Book.Settled(c.Book.Rack().With(next.set, p.Dial, p.To), p.Dial)
			}
		}
		if act.Kind != leaves.Resets && next.String() == what {
			f.Errorf("%s: the place %d leads to where the reader is", what, i)
		}
		if (c.Only == 0 || c.Only == next.at.Subject) && (c.Leaves == nil || !c.Leaves(next.at)) {
			to = append(to, next)
		}
	}
	var pens []image.Rectangle
	for _, of := range drawn.Pens {
		pens = append(pens, of.Area.Inset(-screens.ButtonEdge)) // its frame is round it
	}
	for _, s := range drawn.Spots { // a large button that changes something has one word in it
		if s.Act == leaf.Does && drawn.Acts[s.At](s.Box.Min).Kind == leaves.Writes {
			pens = append(pens, s.Box.Inset(-screens.ButtonEdge))
		}
	}
	f.Boxes(what, drawn.Drawn, pens...)
	f.Fits(what, drawn.Drawn)
	for _, by := range []int{-1, 1} {
		c.turned(f, p, open, s, turned, by)
	}
	return to
}

// more says that dials were set which an act that sets some leaves as they are.
func more(set dials.Set, act leaves.Act) bool {
	if act.Kind == leaves.Goes || len(act.Sets) == 0 {
		return false
	}
	for dial := range set {
		if !slices.ContainsFunc(act.Sets, func(p leaves.Preset) bool { return p.Dial == dial }) {
			return true
		}
	}
	return false
}

// sameList says that two places are pages of one list.
func sameList(a, b leaves.Link) bool {
	a.From, b.From = 0, 0
	return a == b
}

// headed holds a page to saying what it is, of what kind its figures are and whose they are; its ways on
// have names that can be told apart.
func (c Crawl) headed(f atlaskit.Fit, what string, of leaves.Leaf) {
	known := false
	for _, k := range c.Kinds {
		known = known || of.Kind == k
	}
	if of.Title == "" || of.Credit == "" || !known {
		f.Errorf("%s: called %q, of the kind %q, credited to %q", what, of.Title, of.Kind, of.Credit)
	}
	blocks := of.Tall
	for _, column := range of.Wide {
		blocks = append(blocks[:len(blocks):len(blocks)], column.Blocks...)
	}
	for _, b := range blocks {
		see, _ := b.(leaves.See)
		names := map[string]bool{of.Called: true, "": true}
		if of.Called == "" {
			names[of.Title] = true
		}
		for _, w := range see.Ways {
			if names[w.Label] {
				f.Errorf("%s: nobody can tell which %q a way leads to", what, w.Label)
			}
			names[w.Label] = true
		}
	}
}

// turned looks at a page of dials with all of them turned as far as they go one way.
func (c Crawl) turned(f atlaskit.Fit, p *leaf.Painter, open func(dials.Set) (*leaves.Desk, *testkit.Kept[dials.Set]), s state, of []leaves.Act, by int) {
	d, kept := open(s.set)
	moved := false
	for _, act := range of {
		if act.By != by {
			continue
		}
		for before := ""; before != fmt.Sprint(kept.State); moved = true {
			before = fmt.Sprint(kept.State)
			d.Do(act)
		}
	}
	if !moved {
		return
	}
	drawn := leaf.Shown(d, p, "")
	what := fmt.Sprintf("%s, turned to %v", s, kept.State)
	f.Boxes(what, drawn.Drawn)
	f.Fits(what, drawn.Drawn)
}

// acts are what the places of a page do; a place that does many things, such as a map, is asked all over.
func acts(d leaf.Drawn) (out []leaves.Act) {
	const step = 24
	known := map[string]bool{}
	for _, s := range d.Spots {
		switch s.Act {
		case leaf.Does:
			for y := s.Box.Min.Y + step/2; y < s.Box.Max.Y; y += step {
				for x := s.Box.Min.X + step/2; x < s.Box.Max.X; x += step {
					if a := d.Acts[s.At](image.Pt(x, y)); a.Does() && !known[fmt.Sprint(a)] {
						known[fmt.Sprint(a)] = true
						out = append(out, a)
					}
				}
			}
		}
	}
	return out
}
