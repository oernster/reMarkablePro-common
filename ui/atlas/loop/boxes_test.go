package loop_test

import (
	"context"
	"image"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/atlaskit/small"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"
)

// The boxes of the small atlas's planets, one over the other.
const boxes = 2

func boxOf(i int) writing.Box {
	const left, top, step, wide, tall = 900, 300, 400, 600, 200
	b := writing.Box{Look: writing.BoxLook{Px: 40, Step: 50, Most: 1, Inside: 20, Rule: 40, Over: 10}}
	b.Area, b.Scale = screens.Rect(left, top+i*step, wide, tall), 1
	return b
}

// jotters are the small atlas's pages with boxes on those of a planet, whose words are
// saved by themselves. Its fields may be read once the run is over.
type jotters struct {
	*pages
	kit    *notebook.Kit
	words  [boxes]ink.Words
	saves  int
	refuse bool // saving fails, which the page says
	failed bool

	measures bool // it is told of each stroke
	refusing bool // the pen may not write
	reads    bool
	wrote    []surface.Nib
}

func (p *jotters) Page(l surface.Layout, says string) atlas.Drawn {
	d := p.pages.Page(l, says)
	return p.painters.For(l).Said(d, "planet %d, ink %d and %d, typed %q, failed %v", p.desk.Page().Planet, len(p.words[0].Strokes), len(p.words[1].Strokes), p.words[0].Typed, p.failed)
}

func (p *jotters) Boxes(surface.Layout) writing.Boxed {
	if p.desk.Page().Planet == 0 {
		return nil
	}
	if p.measures {
		return traced{jotted{p}}
	}
	return jotted{p}
}

type jotted struct{ of *jotters }

func (j jotted) Boxes() []writing.Box                              { return []writing.Box{boxOf(0), boxOf(1)} }
func (j jotted) Words(i int) ink.Words                             { return j.of.words[i] }
func (j jotted) Put(i int, w ink.Words)                            { j.of.words[i] = w }
func (j jotted) Jot(i int) *notebook.Notebook                      { return j.of.kit.Jot(j.of.words[i].Strokes) }
func (j jotted) Draw(*image.RGBA, int, ink.Words, image.Rectangle) {}

func (j jotted) Keep() (says bool) {
	before := j.of.failed
	j.of.saves++
	j.of.failed = j.of.refuse
	return j.of.failed != before
}

// waits are those a box makes, each over when the test says so.
type waits struct{ still, save, settle, quiet chan time.Time }

func (w waits) after(d time.Duration) <-chan time.Time {
	switch d {
	case writing.StillFor:
		return w.still
	case writing.SaveAfter:
		return w.save
	case writing.SettleFor:
		return w.settle
	case writing.QuietFor:
		return w.quiet
	}
	return time.After(d)
}

// ends has a wait be over, which the app must be waiting for.
func ends(t *testing.T, wait chan<- time.Time) {
	t.Helper()
	select {
	case wait <- time.Time{}:
	case <-time.After(testkit.WaitLimit):
		t.Fatal("the app does not wait")
	}
}

// jotting is the small atlas on the page of Venus, whose first box has words typed in it.
func jotting(t *testing.T, refuse bool, set ...func(*jotters)) (rig, *jotters, waits, context.CancelFunc) {
	t.Helper()
	r := atlaskit.NewRig(t)
	of := func(l surface.Layout) painter {
		p := atlas.New(atlas.For(l), r.Fonts, screens.About{Title: "Small"}, atlas.Firsts{})
		return painter{own{p}, atlaskit.Says(p, r.Places)}
	}
	painters := loop.Painters[painter]{Landscape: of(surface.Landscape), Portrait: of(surface.Portrait)}
	desk := small.Open()
	desk.Show(small.Planets)
	desk.Move(2)
	at := &jotters{pages: &pages{desk: desk, painters: painters, fonts: r.Fonts}, kit: desk.Kit(), refuse: refuse}
	at.words[0].Typed = "typed"
	for _, f := range set {
		f(at)
	}
	w := waits{make(chan time.Time), make(chan time.Time), make(chan time.Time), make(chan time.Time)}
	tablet := r.Tablet()
	tablet.After = w.after
	l := loop.New(tablet, loop.Atlas{Fault: fault, Desk: desk, Pages: at, Painter: func(l surface.Layout) loop.Painter { return painters.For(l) }})
	ctx, cancel := context.WithCancel(context.Background())
	go func() { defer close(r.Done); l.Run(ctx) }()
	t.Cleanup(func() { cancel(); testkit.Stopped(t, r.Done) })
	r.Sees("planet 2, ink 0 and 0")
	return rig{r, desk}, at, w, cancel
}

// moves is the pen at places across a box, one movement for each, all taken.
func (r rig) moves(box int, nib surface.Nib, phase surface.Phase, xs ...int) {
	r.T.Helper()
	b := boxOf(box).Area
	for _, x := range xs {
		r.Screen.Pen(surface.Pen{Phase: phase, At: image.Pt(b.Min.X+x, b.Min.Y+b.Dy()/2), Nib: nib})
	}
	testkit.Eventually(r.T, "the pen's movements taken", func() bool { return len(r.Screen.Pens()) == 0 })
}

func (r rig) line(box int, nib surface.Nib) {
	r.T.Helper()
	r.moves(box, nib, surface.Down, 100)
	r.moves(box, nib, surface.Moved, 200, 300)
	r.moves(box, nib, surface.Up, 300)
}

// again has the page drawn whole again, to see what is on it.
func (r rig) again(parts ...string) {
	r.T.Helper()
	r.Screen.Turn(r.T, r.Screen.Layout())
	r.Sees(parts...)
}

// The pen writes in a box: what it wrote takes the place of what was typed there and shows no
// more than the box again, with the quick refresh; it is saved by itself with no page drawn.
func TestWritingInABoxOfAPage(t *testing.T) {
	t.Parallel()
	r, at, w, cancel := jotting(t, false)
	if writes, quick := r.Screen.Writing(); !writes || quick {
		t.Errorf("before a stroke the pen writes %v, quickly %v", writes, quick)
	}
	frames := r.Screen.Frames()
	r.line(0, surface.Plain)
	r.line(1, surface.Plain)
	ends(t, w.save)
	r.Screen.Hand(1) // taken only once the save has been
	if n := r.Screen.Frames(); n != frames {
		t.Errorf("%d pages were drawn for two strokes and a save", n-frames)
	}
	if _, quick := r.Screen.Writing(); !quick {
		t.Error("ink is shown with the refresh for colours")
	}
	parts := r.Screen.Parts()
	if len(parts) == 0 {
		t.Error("nothing was shown as the pen moved")
	}
	if !slices.Contains(parts, boxOf(0).Area) {
		t.Errorf("what was typed is not taken off the screen: %v", parts)
	}
	for _, p := range parts {
		if !p.In(boxOf(0).Area) && !p.In(boxOf(1).Area) {
			t.Errorf("%v was shown again", p)
		}
	}
	r.again("ink 1 and 1", `typed ""`)
	if _, quick := r.Screen.Writing(); quick {
		t.Error("the page is shown with the refresh for ink")
	}
	r.line(0, surface.Plain)
	cancel() // before the next save is due
	testkit.Stopped(t, r.Done)
	if at.saves != 2 || len(at.words[0].Strokes) != 2 {
		t.Errorf("saved %d times, ink %d", at.saves, len(at.words[0].Strokes))
	}
}

// A save waits while the pen is drawing; one that fails is said and what was written stays.
func TestASaveUnderAStroke(t *testing.T) {
	t.Parallel()
	r, _, w, _ := jotting(t, true)
	r.line(1, surface.Plain)
	r.moves(1, surface.Plain, surface.Down, 50)
	ends(t, w.save)
	r.moves(1, surface.Plain, surface.Moved, 150)
	r.moves(1, surface.Plain, surface.Up, 150)
	ends(t, w.still)
	r.Sees("ink 0 and 2", "failed true")
}

// The eraser end rubs ink out, leaving what is typed; the screen is left to settle before it
// is told again and no page is drawn after.
func TestRubbingOutInABox(t *testing.T) {
	t.Parallel()
	r, _, w, _ := jotting(t, false)
	rubber := surface.Nib{Rubber: true}
	r.line(0, rubber)
	r.line(1, surface.Plain)
	r.again("ink 0 and 1", `typed "typed"`)
	r.Screen.Parts()
	frames := r.Screen.Frames()
	r.moves(1, rubber, surface.Down, 100)
	r.moves(1, rubber, surface.Moved, 200, 300)
	r.moves(1, rubber, surface.Up, 300)
	r.Screen.Hand(1)
	if n := len(r.Screen.Parts()); n != 1 {
		t.Errorf("the screen was told %d times before it settled", n)
	}
	ends(t, w.settle)
	r.Screen.Hand(1)
	if n := len(r.Screen.Parts()); n != 1 || r.Screen.Frames() != frames {
		t.Errorf("then %d times, with %d pages", n, r.Screen.Frames()-frames)
	}
	r.again("ink 0 and 0")
}

// Outside the boxes the pen taps; a tap by a finger ends the stroke under way and keeps it, a
// hand resting on the screen does nothing and over the menu the pen does not write.
func TestThePenBesideTheBoxes(t *testing.T) {
	t.Parallel()
	r, _, _, _ := jotting(t, false)
	next := r.Box(atlas.Move, 1)
	r.Screen.Stroke(surface.Plain, next.Min.Add(next.Size().Div(2)))
	r.Sees("planet 3, ink 0 and 0")
	r.moves(1, surface.Plain, surface.Down, 100)
	r.moves(1, surface.Plain, surface.Moved, 200)
	r.Screen.Hand(2)
	r.moves(1, surface.Plain, surface.Moved, 300)
	r.Does(atlas.Open, 0)
	r.Sees("planet 0, ink 0 and 1") // the list has no boxes
	if writes, _ := r.Screen.Writing(); writes {
		t.Error("the pen writes on a page with no boxes")
	}
	r.Does(planet, 2)
	r.Sees("planet 2")
	r.Does(atlas.Menu, 0)
	r.Sees("menu")
	if writes, _ := r.Screen.Writing(); writes {
		t.Error("the pen writes on the menu")
	}
	r.Screen.TapIn(atlas.For(surface.Portrait).Menu[atlas.MenuBack])
	r.Sees("planet 2, ink 0 and 1")
	if writes, _ := r.Screen.Writing(); !writes {
		t.Error("the pen does not write once the menu is gone")
	}
}
