package screens

import (
	"context"
	"image"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
)

// Screen is where frames go and where taps and turns come from (qtfb on the
// tablet). Each frame shown is drawn in the layout Layout gives; Turns
// signals that the layout may have changed, so what is showing is drawn
// again.
type Screen interface {
	Show(frame *image.RGBA) error
	Layout() surface.Layout
	Turns() <-chan struct{}
	Taps() <-chan image.Point
	Closed() <-chan struct{}
}

// Drawer draws the shared screens in one layout, in an app's own wording:
// Shared is where their parts sit.
type Drawer interface {
	Shared() Geometry
	Menu() *image.RGBA
	About(a About) *image.RGBA
	Choices(title string, labels []string, marked int) *image.RGBA
	Story(v story.View, page int) *image.RGBA
	StoryPages(v story.View) int
}

// MenuTimeout closes a menu or choice screen left open, so a tablet on a
// shelf goes back to what it was showing on its own.
const MenuTimeout = time.Minute

// StoryTimeout returns a story page left alone to what was showing before.
const StoryTimeout = 10 * time.Minute

// What a menu or choice screen answered when no button was chosen: Back on
// a choice screen; nothing because the time ran out; nothing because the
// window closed or the run ended.
const (
	Back    = -1
	Timeout = -2
	Gone    = -3
)

// Session runs the shared screens on Screen. Drawer is the drawer for the
// layout the screen is in now; Guard runs drawing work, turning a panic into
// something the app shows; After waits (time.After in production).
type Session struct {
	Screen Screen
	Drawer func() Drawer
	After  func(time.Duration) <-chan time.Time
	Guard  func(work func())
	Log    logging.Logger
}

// Show puts a frame on the screen, logging a failure.
func (s Session) Show(frame *image.RGBA) {
	if err := s.Screen.Show(frame); err != nil {
		s.Log.Printf("showing a frame: %v", err)
	}
}

// Menu shows the menu and answers the index of the button tapped, else
// Timeout or Gone. A tap outside the buttons is ignored.
func (s Session) Menu(ctx context.Context) int {
	return s.buttons(ctx, func() *image.RGBA { return s.Drawer().Menu() },
		func() []image.Rectangle { return s.Drawer().Shared().Menu })
}

// Choose shows one choice screen and answers the index of the label tapped,
// else Back, Timeout or Gone. A tap on no button is ignored.
func (s Session) Choose(ctx context.Context, title string, labels []string, marked int) int {
	i := s.buttons(ctx, func() *image.RGBA { return s.Drawer().Choices(title, labels, marked) },
		func() []image.Rectangle { return s.Drawer().Shared().ChoiceButtons(len(labels)) })
	if i == Shown(len(labels)) {
		return Back
	}
	return i
}

// About shows an app's About screen and answers Back once Back is tapped,
// else Timeout or Gone. A tap anywhere else is ignored.
func (s Session) About(ctx context.Context, a About) int {
	if i := s.buttons(ctx, func() *image.RGBA { return s.Drawer().About(a) },
		func() []image.Rectangle { return []image.Rectangle{s.Drawer().Shared().AboutBack} }); i < 0 {
		return i
	}
	return Back
}

// Info shows info's Licence when licence is true, else its About, as the
// menu's About and Licence buttons ask; it answers whether the run is gone
// and the refresh wait then due.
func (s Session) Info(ctx context.Context, info Info, licence bool, next <-chan time.Time,
	refresh func() <-chan time.Time) (bool, <-chan time.Time) {
	if licence {
		return s.Licence(ctx, info.Licence, next, refresh)
	}
	return s.About(ctx, info.About) == Gone, next
}

// Licence shows a licence page by page as Story shows a story, drawn once
// since there is nothing more to fetch for it.
func (s Session) Licence(ctx context.Context, v story.View, next <-chan time.Time,
	refresh func() <-chan time.Time) (bool, <-chan time.Time) {
	return s.read(ctx, v, nil, next, refresh)
}

// buttons shows a frame of buttons, drawn again on a turn; it answers the
// index of the one tapped, else Timeout or Gone.
func (s Session) buttons(ctx context.Context, frame func() *image.RGBA, rects func() []image.Rectangle) int {
	draw := func() { s.Guard(func() { s.Show(frame()) }) }
	draw()
	timeout := s.After(MenuTimeout)
	for {
		select {
		case <-ctx.Done():
			return Gone
		case <-s.Screen.Closed():
			return Gone
		case <-timeout:
			return Timeout
		case <-s.Screen.Turns():
			draw()
		case p := <-s.Screen.Taps():
			if i := tapped(rects(), p); i >= 0 {
				return i
			}
		}
	}
}

// tapped is the index of the rectangle holding p; -1 when none does.
func tapped(rects []image.Rectangle, p image.Point) int {
	for i, r := range rects {
		if p.In(r) {
			return i
		}
	}
	return -1
}

// Story shows a story until Back, the timeout, the window closing or ctx
// ending: waiting at once, then what full answers. Refreshes due meanwhile
// still run through refresh, which answers the wait for the next one; Story
// answers whether the run is gone and the wait then due. A turn lays the
// story out again in the other layout; the page kept is the last one there
// if the story now takes fewer.
func (s Session) Story(ctx context.Context, waiting story.View, full func() story.View,
	next <-chan time.Time, refresh func() <-chan time.Time) (bool, <-chan time.Time) {
	return s.read(ctx, waiting, full, next, refresh)
}

// read is Story with full nil when the first view is the whole of it.
func (s Session) read(ctx context.Context, waiting story.View, full func() story.View,
	next <-chan time.Time, refresh func() <-chan time.Time) (bool, <-chan time.Time) {
	v := waiting
	page, pages := 0, 1
	draw := func() {
		s.Guard(func() {
			d := s.Drawer()
			pages = d.StoryPages(v)
			page = max(0, min(page, pages-1))
			s.Show(d.Story(v, page))
		})
	}
	draw()
	if full != nil {
		v = full()
		draw()
	}
	timeout := s.After(StoryTimeout)
	for {
		select {
		case <-ctx.Done():
			return true, next
		case <-s.Screen.Closed():
			return true, next
		case <-timeout:
			return false, next
		case <-next:
			next = refresh()
		case <-s.Screen.Turns():
			draw()
		case p := <-s.Screen.Taps():
			g := s.Drawer().Shared()
			switch {
			case p.In(g.StoryBack):
				return false, next
			case p.In(g.StoryPrev) && page > 0:
				page--
			case p.In(g.StoryNext) && page < pages-1:
				page++
			default:
				continue
			}
			draw()
			timeout = s.After(StoryTimeout)
		}
	}
}
