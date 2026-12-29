// Package gameloop runs a board game's app: it draws the page showing in the layout the tablet is held in, answers taps from the
// places the frame was drawn with, has the computer's moves looked for beside it and keeps an eye on the clocks.
package gameloop

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/writing"
)

// Tablet is what the app runs on, as its composition root hands it over.
type Tablet struct {
	Screen writing.Screen
	Log    logging.Logger
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// Desk is the app's own desk as the loop uses it: all but Do is of the gamedesk.Desk it holds.
type Desk interface {
	Do(a gamedesk.Act, at int)
	Name() string
	Page() gamedesk.Page
	Turned() bool
	Leave()
	Stands(on bool)
	Clocked() time.Duration
	Tick() (changed bool)
	Extras() (acts []gamedesk.Act, labels []string)
	Write() *notebook.Notebook
	Naming() gamedesk.NamingView
	Named(ink.Words)
	Types(letter string, deletes bool)
	Jot() *notebook.Notebook
}

// App is what is run: J names a move the computer is to make, two that are equal asking for the same; A is what a
// search comes to.
type App[J comparable, A any] struct {
	Desk Desk
	// Page draws the page that shows in a layout and Room is the painter it is drawn with.
	Page func(surface.Layout) gameroom.Drawn
	Room func(surface.Layout) *gameroom.Painter
	// Job is what the computer has to do now, false for nothing. Think looks for it until halted says so, apart
	// from the loop; Took hears what came of it.
	Job   func() (J, bool)
	Think func(j J, halted func() bool) (A, error)
	Took  func(J, A, error)
}

// Loop runs one session. Only its own goroutine touches it; a search answers through a channel.
type Loop[J comparable, A any] struct {
	t    Tablet
	app  App[J, A]
	desk Desk

	spots []spots.Spot[gamedesk.Act]
	last  *image.RGBA // as it shows; nil after another screen
	shown gamedesk.Page
	boxes *writing.Boxes // of the page a name is written on

	search *search[J]
	found  chan answer[J, A]
	clock  <-chan time.Time
	holds  func() // lets the tablet sleep again; nil while no clock holds it awake
}

// New is the run of an app on a tablet.
func New[J comparable, A any](t Tablet, of App[J, A]) *Loop[J, A] {
	return &Loop[J, A]{t: t, app: of, desk: of.Desk, boxes: writing.NewBoxes(t.Screen, t.After, t.Log), found: make(chan answer[J, A], 1)}
}

// Run shows the app until ctx ends, the window closes or the menu closes it. A search is over and a game with a
// clock paused before it returns.
func (l *Loop[J, A]) Run(ctx context.Context) {
	defer l.ends()
	l.draw()
	for {
		l.settles()
		select {
		case <-ctx.Done():
			return
		case <-l.t.Screen.Closed():
			return
		case <-l.t.Screen.Turns():
			l.draw()
		case <-l.clock:
			l.guard(func() { l.desk.Tick() })
			l.draw()
		case a := <-l.found:
			left := l.search.left
			if l.search = nil; !left {
				l.guard(func() { l.app.Took(a.job, a.made, a.err) })
				l.draw()
			}
		case <-l.boxes.Settling:
			l.guard(l.boxes.Settle)
		case <-l.boxes.Saving:
			l.guard(func() {
				if l.boxes.Save() {
					l.again()
				}
			})
		case <-l.t.Screen.Hands(): // they undo in a notebook alone
		case p := <-l.t.Screen.Pens():
			taps := false
			if l.guard(func() { taps = l.boxes.Pen(p) }); taps && l.tap(ctx, p.At) {
				return
			}
		case p := <-l.t.Screen.Taps():
			if l.tap(ctx, p) {
				return
			}
		}
	}
}

// ends lets go of all there is before the run is over.
func (l *Loop[J, A]) ends() {
	l.guard(func() { l.boxes.Turn(nil) })
	l.guard(l.desk.Leave)
	l.settles()
	if l.search != nil {
		<-l.found
	}
}

// settles has the search and the clock follow what the desk has become.
func (l *Loop[J, A]) settles() {
	l.searches()
	l.clock = nil
	wait := l.desk.Clocked()
	if wait > 0 {
		l.clock = l.t.After(wait)
	}
	switch {
	case wait > 0 && l.holds == nil:
		l.holds = l.t.Awake()
	case wait == 0 && l.holds != nil:
		l.holds()
		l.holds = nil
	}
}

func (l *Loop[J, A]) layout() surface.Layout  { return l.t.Screen.Layout() }
func (l *Loop[J, A]) room() *gameroom.Painter { return l.app.Room(l.layout()) }

// title is of the page that says that the app itself failed.
func (l *Loop[J, A]) title() string { return l.desk.Name() + " has a fault" }

// draw shows the page: where it is the one that shows already, only what is different on it.
func (l *Loop[J, A]) draw() {
	l.guard(func() {
		b := l.named()
		l.boxes.Turn(b)
		var d gameroom.Drawn
		if b != nil {
			d = b.(*named).drawn
		} else {
			d = l.page()
		}
		l.shows(d, l.shown == l.desk.Page() && b == nil)
	})
}

// again shows what is different on a page being written on, without a change of refresh, which would hold the pen up.
func (l *Loop[J, A]) again() { l.shows(l.page(), true) }

func (l *Loop[J, A]) shows(d gameroom.Drawn, parts bool) {
	if l.desk.Turned() {
		turn(d.Frame)
	}
	was := l.last
	l.spots, l.last, l.shown = d.Spots, d.Frame, l.desk.Page()
	l.boxes.Shown(d.Frame)
	if !parts || was == nil || was.Rect != d.Frame.Rect {
		l.session().Show(d.Frame)
		return
	}
	for _, part := range changed(was, d.Frame) {
		if err := l.t.Screen.ShowPart(d.Frame, part); err != nil {
			l.t.Log.Printf("showing a part: %v", err)
		}
	}
}

// session runs the shared screens on this app's screen.
func (l *Loop[J, A]) session() screens.Session {
	return screens.Session{Screen: l.t.Screen, After: l.t.After, Guard: func(work func()) { l.guard(work) }, Log: l.t.Log}
}

// guard runs work, turning a panic into a log line and a page that says so. It answers whether there was none.
func (l *Loop[J, A]) guard(work func()) (well bool) {
	defer func() {
		if p := recover(); p != nil {
			l.fault(fmt.Sprint(p))
		}
	}()
	work()
	return true
}

func (l *Loop[J, A]) fault(detail string) {
	l.t.Log.Printf("panic: %s", detail)
	l.boxes.Fault()
	d := l.room().Fault(l.title(), detail)
	l.spots, l.last = d.Spots, nil
	l.session().Show(d.Frame)
}
