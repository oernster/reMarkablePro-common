package writing

import (
	"image"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/theme"
)

const (
	stripTall = 300
	pageTall  = 1590 // all of what is left of the portrait screen
	firstLine = 80
	told      = "The app says so."
	// The acts of an app that has a strip.
	rate   = Own + iota - 4
	remove // the page
	whisk  // the notebook away
)

// striped draws a strip of an app's own: a grey one with a place on it for each act.
type striped struct {
	drawn
	rated *int
}

func (p striped) add(d Drawn, part image.Rectangle) Drawn {
	strip := p.g.Strip
	if r := part.Intersect(strip); !r.Empty() {
		*p.rated++ // which counts how often it is drawn
	}
	each := strip.Dx() / 3
	for i, act := range []Act{rate, remove, whisk} {
		d.Spots = append(d.Spots, Spot{Box: image.Rect(i*each, strip.Min.Y, (i+1)*each, strip.Max.Y), Act: act})
	}
	p.places.Set(d.Spots)
	return d
}

func (p striped) Page(n *notebook.Notebook, l Look) Drawn {
	return p.add(p.drawn.Page(n, l), image.Rect(0, 0, p.g.Width, p.g.Height))
}

func (p striped) Part(frame *image.RGBA, n *notebook.Notebook, l Look, part image.Rectangle) Drawn {
	return p.add(p.drawn.Part(frame, n, l, part), part)
}

// striping is a notebook open under a strip; strips counts how often that is drawn.
func striping(t *testing.T) (r *rig, w waits, strips *int, taps *[]Act) {
	r, strips, taps = newRig(t), new(int), new([]Act)
	w = waits{make(chan time.Time), make(chan time.Time), make(chan time.Time), make(chan time.Time)}
	r.after = w.after
	r.around = func(d drawn) Drawer {
		d.Painter = New(d.g.Under(stripTall, pageTall, firstLine), d.fonts)
		return striped{d, strips}
	}
	r.own = func(s Spot, n *notebook.Notebook) Then {
		*taps = append(*taps, s.Act)
		switch s.Act {
		case remove:
			n.AddPage()
			return Whole
		case whisk:
			return Taken
		}
		n.Tell(told)
		return Stays
	}
	r.start()
	r.sees(written + "0 strokes")
	testkit.Eventually(t, "the pen to write", func() bool { writes, quick := r.screen.Writing(); return writes && quick })
	return r, w, strips, taps
}

// A strip makes the paper shorter, not the page: upright all of it shows; on its side both
// halves do. The choices of a tool and what is said open under it.
func TestAStripLeavesThePageWhole(t *testing.T) {
	t.Parallel()
	up, side := portrait.Under(stripTall, pageTall, firstLine), landscape.Under(stripTall, pageTall, firstLine)
	if up.Lower != 0 || up.Shown(false).Y1 != pageTall {
		t.Errorf("upright the page shows to %v, its lower half from %v", up.Shown(false).Y1, up.Lower)
	}
	if got := side.Shown(true).Y1; got != pageTall {
		t.Errorf("the lower half ends at %v", got)
	}
	for _, g := range []Geometry{up, side} {
		for what, r := range map[string]image.Rectangle{"the paper": g.Area, "the choices": g.Panel, "the note": g.Note} {
			if r.Overlaps(g.Strip) || r.Empty() {
				t.Errorf("%s: %s is at %v, the strip at %v", g.name(), what, r, g.Strip)
			}
		}
		if at := g.Lines(0, pageTall); at[0] != firstLine || at[len(at)-1] >= pageTall {
			t.Errorf("%s: ruled at %v", g.name(), at)
		}
	}
}

// Nothing is drawn in the strip: no title, no line and no ink, wherever the pen goes.
func TestNothingIsDrawnInTheStrip(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g.Under(stripTall, pageTall, firstLine))
		n := blank(t)
		through(n, p.g.OnPage(image.Pt(300, p.g.Area.Min.Y+100), false), p.g.OnPage(image.Pt(600, p.g.Strip.Min.Y-20), false))
		d := p.Page(n, Look{})
		for y := p.g.Strip.Min.Y; y < p.g.Strip.Max.Y; y++ {
			for x := range g.Width {
				if d.Frame.RGBAAt(x, y) != theme.White {
					t.Fatalf("%s: something is drawn at %d, %d", g.name(), x, y)
				}
			}
		}
	}
}

// Writing never draws the strip again; a tap on it by the pen does as a finger's, draws it
// again and leaves no ink.
func TestWritingUnderAStrip(t *testing.T) {
	t.Parallel()
	r, _, strips, taps := striping(t)
	before := *strips
	r.screen.Parts()
	top := portrait.Under(stripTall, pageTall, firstLine).Area.Min.Y
	r.stroke(image.Pt(300, top+200), image.Pt(500, top+4), image.Pt(700, top-60), image.Pt(900, top+90))
	r.again("1 strokes")
	for _, p := range r.screen.Parts() {
		if p.Overlaps(portrait.Under(stripTall, pageTall, firstLine).Strip) {
			t.Errorf("writing drew %v again", p)
		}
	}
	if *strips != before+1 { // once for the page drawn whole again
		t.Errorf("the strip was drawn %d times", *strips-before)
	}
	strip := r.places.Find(t, rate, 0)
	r.stroke(strip.Min.Add(strip.Size().Div(2)))
	r.again("1 strokes")
	r.does(rate, 0)
	note := portrait.Under(stripTall, pageTall, firstLine).Note
	testkit.Eventually(t, "what the app says is drawn", func() bool { return slices.Contains(r.screen.Parts(), note) })
	r.does(remove, 0)
	r.sees("Page 2 of 2")
	if !slices.Equal(*taps, []Act{rate, rate, remove}) {
		t.Errorf("the app was asked %v", *taps)
	}
	r.does(Finish, 0)
	if r.left(); r.kept().Written() != 1 {
		t.Error("the ink is not kept")
	}
}

// A notebook the app took away is not saved again, whatever of it was not saved.
func TestANotebookTakenAway(t *testing.T) {
	t.Parallel()
	r, _, _, _ := striping(t)
	r.line(1000)
	r.does(whisk, 0)
	if r.left() {
		t.Error("the run is over")
	}
	if r.books.Writes() != 0 {
		t.Error("it is saved again")
	}
}

// A save under way ends before the app is asked, which may take the notebook away.
func TestASaveUnderWayEndsFirst(t *testing.T) {
	t.Parallel()
	n := blank(t)
	through(n, across(400)...)
	b := &open{Pad: Pad{Own: func(Spot, *notebook.Notebook) Then {
		if n.Unsaved() {
			t.Error("asked while it was being saved")
		}
		return Taken
	}}, n: n, saving: make(chan error, 1)}
	work := n.Saving()
	go func(done chan error) { done <- work() }(b.saving)
	b.own(Spot{Act: whisk})
	if b.flush(); !b.taken || !b.left {
		t.Error("it is not left")
	}
}

// ink.Whole reaches past a page made shorter, never short of it.
func TestAWholePageIsAllOfAShorterOne(t *testing.T) {
	t.Parallel()
	if g := portrait.Under(stripTall, pageTall, firstLine); g.Pixels(ink.Whole, false) != g.Area {
		t.Errorf("all of it takes %v of %v", g.Pixels(ink.Whole, false), g.Area)
	}
}
