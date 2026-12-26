package atlaskit

import (
	"context"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"
)

// Rig is the tablet a test runs an atlas on, held in portrait: what stands in for
// its screen, the web and its files.
type Rig struct {
	T      *testing.T
	Fonts  *canvas.Fonts
	Screen *testkit.Screen
	Places *Places
	Lib    *testkit.Library
	Web    *testkit.Web
	Books  *testkit.Notebooks[string]
	Holds  testkit.Holds
	Log    *testkit.Log
	Done   chan struct{} // closed once the run is over
}

// NewRig is a tablet nothing has been kept on.
func NewRig(t *testing.T) *Rig {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return &Rig{T: t, Fonts: fonts, Screen: testkit.NewScreen(surface.Portrait), Places: &Places{}, Lib: testkit.NewLibrary(), Web: testkit.NewWeb(),
		Books: &testkit.Notebooks[string]{}, Log: &testkit.Log{}, Done: make(chan struct{})}
}

// Tablet is the rig as the loop has it.
func (r *Rig) Tablet() loop.Tablet {
	return loop.Tablet{
		Stock: reading.Stock{Source: r.Web, Library: r.Lib, Pictures: r.Web, Log: r.Log},
		Has:   atlas.Has(r.Fonts), Log: r.Log, Screen: r.Screen, After: time.After, Awake: r.Holds.Hold,
	}
}

// Runs has l run until the test ends.
func (r *Rig) Runs(l *loop.Loop) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(r.Done)
		l.Run(ctx)
	}()
	r.T.Cleanup(func() { cancel(); testkit.Stopped(r.T, r.Done) })
}

// Sees waits for a frame that says each of parts.
func (r *Rig) Sees(parts ...string) testkit.Shown {
	r.T.Helper()
	return r.Screen.Sees(r.T, parts...)
}

// Box is the place that does act on the frame showing.
func (r *Rig) Box(act atlas.Act, at int) image.Rectangle {
	r.T.Helper()
	return r.Places.Page.Find(r.T, act, at)
}

// Does taps the place that does act on the frame showing.
func (r *Rig) Does(act atlas.Act, at int) {
	r.T.Helper()
	r.Screen.TapIn(r.Box(act, at))
}

// Pens taps the place of a notebook that does act.
func (r *Rig) Pens(act writing.Act, at int) {
	r.T.Helper()
	r.Screen.TapIn(r.Places.Pad.Find(r.T, act, at))
}

// Along taps so far across the place that does act.
func (r *Rig) Along(act atlas.Act, part float64) {
	r.T.Helper()
	box := r.Box(act, 0)
	r.Screen.Tap(image.Pt(box.Min.X+int(part*float64(box.Dx())), box.Min.Y+box.Dy()/2))
}

// Menu opens the corner menu and taps a button of it.
func (r *Rig) Menu(button int) {
	r.T.Helper()
	r.Does(atlas.Menu, 0)
	r.Sees("menu")
	r.Screen.TapIn(atlas.For(surface.Portrait).Menu[button])
}

// Key taps the key of the search's board that types or does something.
func (r *Rig) Key(board []keys.Key, types string, does keys.Doing) {
	r.T.Helper()
	r.Press(atlas.Key, board, types, does)
}

// Press is Key on a board whose keys do act.
func (r *Rig) Press(act atlas.Act, board []keys.Key, types string, does keys.Doing) {
	r.T.Helper()
	for i, k := range board {
		if k.Types == types && k.Does == does {
			r.Does(act, i)
			return
		}
	}
	r.T.Fatalf("no key types %q", types)
}

// Types taps a key for each letter or digit, seeing it drawn before the next.
func (r *Rig) Types(board []keys.Key, word string) {
	r.T.Helper()
	for _, l := range word {
		r.Key(board, string(l), keys.Typing)
		r.Sees()
	}
}

// Whole waits until an article with both its pictures is kept.
func (r *Rig) Whole(title string) {
	r.T.Helper()
	testkit.Eventually(r.T, "the pictures are kept", func() bool {
		return r.Web.Has(testkit.PictureLink(title+".jpg")) && r.Web.Has(testkit.PictureLink(title+testkit.LastPicture))
	})
	testkit.Eventually(r.T, "the tablet may sleep", func() bool { return r.Holds.Held() == 0 })
}
