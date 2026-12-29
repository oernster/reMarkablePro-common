package deskkit

import (
	"context"
	"errors"
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
)

// Seen is what an app stood at as it last showed something.
type Seen struct {
	Page         gamedesk.Page
	Spots        []spots.Spot[gamedesk.Act]
	Said         string // on a game's page
	Moves, Whole int
	Named        bool              // a name is written or typed
	Parts        []image.Rectangle // since the last whole frame
	Size         image.Point
	Turned       bool
}

// Panel is a screen that notes what the app stood at, on the app's own goroutine, in place of the frames.
type Panel struct {
	*testkit.Screen
	desk gameloop.Desk
	game func() (said string, moves int)
	mu   sync.Mutex
	at   Seen
	// Boom has the next part shown panic; Fails has the screen take no more.
	Boom, Fails atomic.Bool
}

func (p *Panel) Show(f *image.RGBA) error {
	p.notes(func(s *Seen) { s.Whole++; s.Parts, s.Size = nil, f.Rect.Max })
	return nil
}

func (p *Panel) ShowPart(_ *image.RGBA, part image.Rectangle) error {
	if p.Boom.Swap(false) {
		panic("a bug")
	}
	p.notes(func(s *Seen) { s.Parts = append(s.Parts, part) })
	if p.Fails.Load() {
		return errors.New("no window")
	}
	return nil
}

func (p *Panel) notes(also func(*Seen)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := &p.at
	s.Page, s.Turned, s.Said, s.Moves = p.desk.Page(), p.desk.Turned(), "", 0
	if s.Page == gamedesk.Play || s.Page == gamedesk.Trying || s.Page == gamedesk.Replay {
		s.Said, s.Moves = p.game()
	}
	s.Named = s.Page == gamedesk.Naming && !p.desk.Naming().Name.Empty()
	also(s)
}

func (p *Panel) drawn(d gameroom.Drawn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.at.Spots = d.Spots
}

// Now is what it stands at.
func (p *Panel) Now() Seen {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.at
}

// Rig is an app running on a screen a test taps.
type Rig struct {
	T     *testing.T
	Panel *Panel
	Holds testkit.Holds
	Log   testkit.Log
	Due   chan time.Time // what every wait of the app waits for
	Waits atomic.Int64   // the last one asked for
	Room  func(surface.Layout) *gameroom.Painter
	Done  chan struct{}
	stop  context.CancelFunc
}

// Runs starts an app; game answers what its page of a game says with how many moves were made.
func Runs[J comparable, A any](t *testing.T, of gameloop.App[J, A], files screens.Files, game func() (said string, moves int)) *Rig {
	t.Helper()
	info, err := screens.NewInfo(files)
	if err != nil {
		t.Fatal(err)
	}
	r := &Rig{T: t, Panel: &Panel{Screen: testkit.NewScreen(surface.Landscape), desk: of.Desk, game: game}, Due: make(chan time.Time), Room: of.Room, Done: make(chan struct{})}
	page := of.Page
	of.Page = func(l surface.Layout) gameroom.Drawn {
		d := page(l)
		r.Panel.drawn(d)
		return d
	}
	run := gameloop.New(gameloop.Tablet{
		Screen: r.Panel, Log: &r.Log, Awake: r.Holds.Hold, Info: info,
		After: func(d time.Duration) <-chan time.Time { r.Waits.Store(int64(d)); return r.Due },
	}, of)
	ctx, stop := context.WithCancel(context.Background())
	r.stop = stop
	go func() { defer close(r.Done); run.Run(ctx) }()
	t.Cleanup(r.Ends)
	r.Sees("the first page", func(s Seen) bool { return s.Whole == 1 })
	return r
}

// Ends stops the app, which answers for nothing being left running.
func (r *Rig) Ends() {
	r.stop()
	testkit.Stopped(r.T, r.Done)
	testkit.Eventually(r.T, "the tablet let go", func() bool { return r.Holds.Held() == 0 })
}

// Sees waits for what holds of the app.
func (r *Rig) Sees(what string, holds func(Seen) bool) Seen {
	r.T.Helper()
	testkit.Eventually(r.T, what, func() bool { return holds(r.Panel.Now()) })
	return r.Panel.Now()
}

// Box is where a place is on the page showing.
func (r *Rig) Box(act gamedesk.Act, at int) (out image.Rectangle) {
	r.T.Helper()
	r.Sees("a place to tap", func(s Seen) bool {
		for _, p := range s.Spots {
			if p.Act == act && p.At == at {
				out = p.Box
				return true
			}
		}
		return false
	})
	if s := r.Panel.Now(); s.Turned {
		out = image.Rectangle{Min: s.Size.Sub(out.Max), Max: s.Size.Sub(out.Min)}
	}
	return out
}

// Middle is that of a box.
func Middle(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }

// Taps taps a place on the page.
func (r *Rig) Taps(act gamedesk.Act, at int) {
	r.T.Helper()
	r.Panel.Tap(Middle(r.Box(act, at)))
}

// Menu opens the corner menu of so many rows and taps one of them.
func (r *Rig) Menu(row, of int) {
	r.T.Helper()
	n := r.Panel.Now().Whole
	r.Taps(gamedesk.Menu, 0)
	s := r.Sees("the menu", func(s Seen) bool { return s.Whole > n })
	r.Panel.Tap(r.At(s, Middle(screens.MenuRows(s.Size, of)[row])))
}

// At is a place as whoever the page is turned to sees it.
func (r *Rig) At(s Seen, p image.Point) image.Point {
	if s.Turned {
		return s.Size.Sub(image.Pt(1, 1)).Sub(p)
	}
	return p
}
