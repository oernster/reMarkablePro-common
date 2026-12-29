package screens

import (
	"context"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
)

// fakeScreen records what was shown and takes taps, turns and a close.
type fakeScreen struct {
	shown  chan string
	taps   chan image.Point
	turns  chan struct{}
	closed chan struct{}
}

func newScreen() *fakeScreen {
	return &fakeScreen{shown: make(chan string, 16), taps: make(chan image.Point), turns: make(chan struct{}), closed: make(chan struct{})}
}

func (s *fakeScreen) Show(f *image.RGBA) error {
	s.shown <- string(f.Pix)
	return nil
}
func (s *fakeScreen) Layout() surface.Layout   { return surface.Landscape }
func (s *fakeScreen) Turns() <-chan struct{}   { return s.turns }
func (s *fakeScreen) Taps() <-chan image.Point { return s.taps }
func (s *fakeScreen) Closed() <-chan struct{}  { return s.closed }

// fakeDrawer names each frame in its pixels, so a test reads what was drawn.
type fakeDrawer struct{ pages int }

func drawn(s string) *image.RGBA { return &image.RGBA{Pix: []byte(s)} }

func (fakeDrawer) Shared() Geometry                   { return For(surface.Landscape, 2) }
func (fakeDrawer) Menu(under *image.RGBA) *image.RGBA { return drawn("menu" + string(under.Pix)) }
func (fakeDrawer) Licence(v story.View, page int) *image.RGBA {
	return drawn("licence:" + v.Title + ":" + string(rune('0'+page)))
}
func (fakeDrawer) About(a About) *image.RGBA                       { return drawn("about:" + a.Title) }
func (fakeDrawer) Choices(t string, _ []string, _ int) *image.RGBA { return drawn("choices:" + t) }
func (fakeDrawer) Story(v story.View, page int) *image.RGBA {
	return drawn(v.Title + ":" + string(rune('0'+page)))
}
func (d fakeDrawer) StoryPages(story.View) int { return d.pages }

type discard struct{}

func (discard) Printf(string, ...any) {}

// rig is a session on a fake screen whose waits all end when tick fires.
func rig(pages int) (Session, *fakeScreen, chan time.Time) {
	s := newScreen()
	tick := make(chan time.Time)
	return Session{
		Screen: s, Drawer: func() Drawer { return fakeDrawer{pages: pages} },
		After: func(time.Duration) <-chan time.Time { return tick },
		Guard: func(work func()) { work() }, Log: discard{}, Under: func() *image.RGBA { return drawn("") },
	}, s, tick
}

func centre(r image.Rectangle) image.Point { return r.Min.Add(r.Size().Div(2)) }

func expect(t *testing.T, s *fakeScreen, want string) {
	t.Helper()
	if got := <-s.shown; got != want {
		t.Fatalf("shown %q, want %q", got, want)
	}
}

func TestMenuAnswersTheButtonTappedAndIgnoresOtherTaps(t *testing.T) {
	t.Parallel()
	ses, s, _ := rig(1)
	got := make(chan int)
	go func() { got <- ses.Menu(context.Background()) }()
	expect(t, s, "menu")
	s.taps <- image.Pt(0, 0)
	s.turns <- struct{}{}
	expect(t, s, "menu")
	s.taps <- centre(For(surface.Landscape, 2).Menu[1])
	if i := <-got; i != 1 {
		t.Errorf("menu answered %d, want 1", i)
	}
}

func TestChooseEndsWithBackTimeoutOrGone(t *testing.T) {
	t.Parallel()
	labels := []string{"a", "b"}
	buttons := For(surface.Landscape, 2).ChoiceButtons(len(labels))
	for _, c := range []struct {
		name string
		end  func(s *fakeScreen, tick chan time.Time)
		want int
	}{
		{"back", func(s *fakeScreen, _ chan time.Time) { s.taps <- centre(buttons[len(labels)]) }, Back},
		{"choice", func(s *fakeScreen, _ chan time.Time) { s.taps <- centre(buttons[0]) }, 0},
		{"timeout", func(_ *fakeScreen, tick chan time.Time) { tick <- time.Time{} }, Timeout},
		{"closed", func(s *fakeScreen, _ chan time.Time) { close(s.closed) }, Gone},
	} {
		ses, s, tick := rig(1)
		got := make(chan int)
		go func() { got <- ses.Choose(context.Background(), "T", labels, 0) }()
		expect(t, s, "choices:T")
		c.end(s, tick)
		if i := <-got; i != c.want {
			t.Errorf("%s: answered %d, want %d", c.name, i, c.want)
		}
	}
	ses, s, _ := rig(1)
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan int)
	go func() { got <- ses.Choose(ctx, "T", labels, 0) }()
	expect(t, s, "choices:T")
	cancel()
	if i := <-got; i != Gone {
		t.Errorf("cancelled: answered %d, want Gone", i)
	}
}

func TestStoryTurnsPagesWithinTheStoryThenGoesBack(t *testing.T) {
	t.Parallel()
	ses, s, _ := rig(2)
	due := make(chan time.Time)
	g := For(surface.Landscape, 2)
	refreshed := make(chan struct{}, 1)
	refresh := func() <-chan time.Time { refreshed <- struct{}{}; return nil }
	type end struct {
		gone bool
		next <-chan time.Time
	}
	got := make(chan end)
	go func() {
		gone, next := ses.Story(context.Background(), story.View{Title: "w"}, func() story.View { return story.View{Title: "f"} }, due, refresh)
		got <- end{gone, next}
	}()
	expect(t, s, "w:0")
	expect(t, s, "f:0")
	s.taps <- centre(g.StoryPrev) // no earlier page: ignored
	s.taps <- centre(g.StoryNext)
	expect(t, s, "f:1")
	s.taps <- centre(g.StoryNext) // no later page: ignored
	s.turns <- struct{}{}
	expect(t, s, "f:1")
	s.taps <- centre(g.StoryPrev)
	expect(t, s, "f:0")
	due <- time.Time{} // a refresh falls due while reading
	<-refreshed
	s.taps <- centre(g.StoryBack)
	if e := <-got; e.gone || e.next != nil {
		t.Errorf("back answered gone %v, next %v", e.gone, e.next)
	}
}

func TestStoryEndsOnTimeoutCloseOrCancel(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		end  func(s *fakeScreen, tick chan time.Time, cancel func())
		gone bool
	}{
		{"timeout", func(_ *fakeScreen, tick chan time.Time, _ func()) { tick <- time.Time{} }, false},
		{"closed", func(s *fakeScreen, _ chan time.Time, _ func()) { close(s.closed) }, true},
		{"cancelled", func(_ *fakeScreen, _ chan time.Time, cancel func()) { cancel() }, true},
	} {
		ses, s, tick := rig(1)
		ctx, cancel := context.WithCancel(context.Background())
		got := make(chan bool)
		go func() {
			gone, _ := ses.Story(ctx, story.View{Title: "w"}, func() story.View { return story.View{Title: "f"} }, nil, nil)
			got <- gone
		}()
		expect(t, s, "w:0")
		expect(t, s, "f:0")
		c.end(s, tick, cancel)
		if gone := <-got; gone != c.gone {
			t.Errorf("%s: gone %v, want %v", c.name, gone, c.gone)
		}
		cancel()
	}
}
