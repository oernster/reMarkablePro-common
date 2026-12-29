package leaf_test

import (
	"context"
	"image"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/leaf"
)

// On the running app the pen writes in a box; a tap on another part of the page then changes the entry as it
// is, with what was written.
func TestWritingOnTheRunningApp(t *testing.T) {
	t.Parallel()
	r := atlaskit.NewRig(t)
	store := &ledger.Store{All: ledger.Full()}
	book := ledger.Open(store, &ledger.Copies{})
	desk := leafkit.Desk(book, &testkit.Kept[dials.Set]{})
	portrait := painter(t, surface.Portrait)
	desk.Do(leaves.To(book.Page(store.All[1])))
	tasting := leaf.Shown(desk, portrait, "")
	ctx, cancel := context.WithCancel(context.Background())
	run := leaf.Run(leaf.Deps{Tablet: r.Tablet(), Fault: "a fault", Desk: desk, Painters: loop.Painters[*leaf.Painter]{Landscape: painter(t, surface.Landscape), Portrait: painter(t, surface.Portrait)}})
	go func() { defer close(r.Done); run.Run(ctx) }()
	t.Cleanup(func() { cancel(); testkit.Stopped(t, r.Done) })
	frames := func(than int) {
		t.Helper()
		testkit.Eventually(t, "another frame", func() bool { return r.Screen.Frames() > than })
	}
	write := func(box image.Rectangle) {
		t.Helper()
		before := len(r.Screen.Parts())
		at := box.Min.Add(box.Size().Div(2))
		r.Screen.Stroke(surface.Plain, at, at.Add(image.Pt(60, 20)))
		testkit.Eventually(t, "the stroke is drawn", func() bool { return len(r.Screen.Parts()) > before })
	}
	// tap taps what does to on a page as it was drawn.
	tap := func(of leaf.Drawn, is func(leaves.Act) bool) {
		t.Helper()
		for _, s := range of.Spots {
			at := s.Box.Min.Add(s.Box.Size().Div(2))
			if s.Act == leaf.Does && is(of.Acts[s.At](at)) {
				n := r.Screen.Frames()
				r.Screen.Tap(at)
				frames(n)
				return
			}
		}
		t.Fatal("nothing does it")
	}
	frames(0)
	write(tasting.Pens[1].Area)
	var writes int
	const best = 2 + 5 // the buttons that clear its two boxes come first, then those of the ratings
	tap(tasting, func(a leaves.Act) bool {
		if a.Kind == leaves.Writes {
			writes++
		}
		return a.Kind == leaves.Writes && writes == best
	})
	cancel()
	testkit.Stopped(t, r.Done)
	if e := store.All[2]; len(e.Words["taste"].Strokes) != 1 || e.Rating != 5 {
		t.Errorf("kept is %+v", e)
	}
}
