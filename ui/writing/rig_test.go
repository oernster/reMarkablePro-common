package writing

import (
	"context"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

// drawn is the real painter with the places it draws, its frames saying what was
// drawn in place of the drawing.
type drawn struct {
	*Painter
	places *testkit.Places[Act]
}

func (p drawn) Page(n *notebook.Notebook, l Look) Drawn {
	if n.Page().Paper == broken {
		panic("paper bug")
	}
	d := p.Painter.Page(n, l)
	p.places.Set(d.Spots)
	d.Frame = testkit.Frame(p.g.Width, p.g.Height, "notebook %s, %s, %d strokes, open %d, lower %v: %s",
		n.Title, n.Where(), len(n.Page().Layer().Strokes), l.Open, l.Lower, n.Note())
	return d
}

func (p drawn) Part(frame *image.RGBA, n *notebook.Notebook, l Look, part image.Rectangle) Drawn {
	d := p.Painter.Part(image.NewRGBA(frame.Rect), n, l, part)
	p.places.Set(d.Spots)
	return d
}

// broken is the paper that has the painter fail.
const broken = ink.Squared

// asker draws the one shared screen a pad asks on.
type asker struct{ screens.Drawer }

func (asker) Shared() screens.Geometry { return screens.For(surface.Portrait, 1) }
func (asker) Choices(title string, labels []string, _ int) *image.RGBA {
	return testkit.Frame(portrait.Width, portrait.Height, "choose %s: %s", title, labels[0])
}

// rig is a pad running on a pretend tablet.
type rig struct {
	t      *testing.T
	screen *testkit.Screen
	places *testkit.Places[Act]
	books  *testkit.Notebooks[string]
	log    *testkit.Log
	after  func(time.Duration) <-chan time.Time
	menus  chan bool // what the menu answers
	done   chan bool // whether the run is over, once it is left
	// around puts what is an app's own round a painter and own answers a tap on it; nil for none.
	around func(drawn) Drawer
	own    func(Spot, *notebook.Notebook) Then
}

func newRig(t *testing.T) *rig {
	return &rig{t: t, screen: testkit.NewScreen(surface.Portrait), places: &testkit.Places[Act]{}, books: &testkit.Notebooks[string]{},
		log: &testkit.Log{}, after: time.After, menus: make(chan bool), done: make(chan bool, 1)}
}

func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	if r.around == nil {
		r.around = func(d drawn) Drawer { return d }
	}
	painters := map[surface.Layout]Drawer{
		surface.Portrait: r.around(drawn{New(portrait, fonts), r.places}), surface.Landscape: r.around(drawn{New(landscape, fonts), r.places}),
	}
	pad := Pad{
		Screen: r.screen, Own: r.own, Drawer: func(l surface.Layout) Drawer { return painters[l] },
		Session: screens.Session{Screen: r.screen, Drawer: func() screens.Drawer { return asker{} }, After: r.after, Guard: func(work func()) { work() }, Log: r.log},
		Menu: func(_ context.Context, over screens.Over) bool {
			under := over(screens.Session{Screen: r.screen, Drawer: func() screens.Drawer { return asker{} }}).Under()
			r.screen.Show(testkit.Frame(portrait.Width, portrait.Height, "menu over %s", under.Pix))
			return <-r.menus
		},
		Fault: func(detail string) *image.RGBA {
			return testkit.Frame(portrait.Width, portrait.Height, "fault %s", detail)
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		r.done <- pad.Run(ctx, opens(r.books, r.log))
	}()
	r.t.Cleanup(func() { cancel(); testkit.Stopped(r.t, stopped) })
}

func (r *rig) sees(parts ...string) {
	r.t.Helper()
	r.screen.Sees(r.t, parts...)
}

// does taps the place that does act on the frame showing.
func (r *rig) does(act Act, at int) {
	r.t.Helper()
	r.screen.TapIn(r.places.Find(r.t, act, at))
}

// chooses taps choice i of the one asked about; the one after it is Back.
func (r *rig) chooses(i int) {
	r.screen.TapIn(asker{}.Shared().ChoiceButtons(1)[i])
}

// left waits for the notebook to be left; it answers whether the run is over.
func (r *rig) left() bool {
	r.t.Helper()
	select {
	case gone := <-r.done:
		if writes, quick := r.screen.Writing(); writes || quick {
			r.t.Errorf("once left the pen writes %v, quickly %v", writes, quick)
		}
		return gone
	case <-time.After(testkit.WaitLimit):
		r.t.Fatal("the notebook is not left")
	}
	return false
}

// waits are those a notebook makes, each over when the test says so.
type waits struct{ still, save, settle, dark chan time.Time }

func (w waits) after(d time.Duration) <-chan time.Time {
	switch d {
	case StillFor:
		return w.still
	case SaveAfter:
		return w.save
	case SettleFor:
		return w.settle
	case DarkFor:
		return w.dark
	}
	return time.After(d)
}

const written = "notebook Winter moth, Page 1 of 1, "

// writing is a notebook open.
func writing(t *testing.T) (*rig, waits) {
	r, w := newRig(t), waits{make(chan time.Time), make(chan time.Time), make(chan time.Time), make(chan time.Time)}
	r.after = w.after
	r.start()
	r.sees(written + "0 strokes")
	testkit.Eventually(t, "the pen to write", func() bool { writes, quick := r.screen.Writing(); return writes && quick })
	return r, w
}

// line is a stroke across the page y pixels down it.
func (r *rig) line(y int) {
	r.stroke(image.Pt(300, y), image.Pt(500, y+4), image.Pt(700, y), image.Pt(900, y+3))
}

func (r *rig) stroke(through ...image.Point) {
	r.screen.Stroke(surface.Plain, through...)
	r.settled()
}

// settled waits until the app has taken all the pen did.
func (r *rig) settled() {
	r.t.Helper()
	testkit.Eventually(r.t, "the pen's movements taken", func() bool { return len(r.screen.Pens()) == 0 })
}

// again has the screen drawn whole again, to see what is on it.
func (r *rig) again(parts ...string) {
	r.t.Helper()
	r.settled()
	r.screen.Turn(r.t, r.screen.Layout())
	r.sees(parts...)
}

func (r *rig) kept() ink.Book {
	r.t.Helper()
	b, err := r.books.Read("Winter moth")
	if err != nil {
		r.t.Fatal(err)
	}
	return b
}
