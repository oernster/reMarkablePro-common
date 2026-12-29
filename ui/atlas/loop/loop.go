// Package loop runs an atlas: it draws what is showing in the layout the tablet
// is held in, answers taps from the places the frame was drawn with and has the
// articles asked for fetched beside it. The pages of an app's subjects are its
// own, which it hands over as Pages; what every atlas has is run here.
package loop

import (
	"context"
	"fmt"
	"image"
	"time"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"
)

// Painter draws the frames every atlas has in one layout.
type Painter interface {
	screens.Drawer
	// Shell is where the parts every atlas has sit.
	Shell() atlas.Geometry
	Message(title, detail string) atlas.Drawn

	// Pad draws the notebooks and Notes the list of them.
	Pad() writing.Drawer
	Notes(of []words.Written, page int) atlas.Drawn

	Bookmarks(rows []words.Listed, keeps, written bool, note string, page int) atlas.Drawn
	Find(of words.Search, page int) atlas.Drawn

	Lay(v story.View) screens.StoryLayout
	Article(r reading.Reading, l screens.StoryLayout, page int) atlas.Drawn
}

// Painters are an app's painters for both layouts.
type Painters[P any] struct{ Landscape, Portrait P }

// For is the painter for layout l.
func (p Painters[P]) For(l surface.Layout) P {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Desk is what the loop asks of an app's desk, all of which the shared one
// answers.
type Desk interface {
	Article() string
	Contents()
	ShowTile(at int)
	First()
	Move(n int)

	Bookmarks() (rows []words.Listed, keeps bool)
	Keep() string
	Drop(at int) string
	Return(at int)

	Find(typed string) words.Search
	Look(at int)

	Notes() []words.Written
	HasNotes() bool
	OpenNotes(at int)
	Write() *notebook.Notebook
	Wrote()

	Figures() story.View
}

// LastLookedAt is the page of a list that has the thing last looked at.
const LastLookedAt = -1

// Pages are those of an app's subjects. An app may show a question or a list of
// its own in place of one until Leave is called.
type Pages interface {
	// Page draws what is showing; says is how the article about it is coming.
	Page(l surface.Layout, says string) atlas.Drawn
	// Tap answers a tap in a place that asks for one of the app's own acts.
	Tap(l surface.Layout, s atlas.Spot, at image.Point)
	// Turn goes to a page of the list showing.
	Turn(page int)
	// Leave goes back to the desk's own page at the start of its list.
	Leave()
}

// Dragger is Pages with something on them that a drag moves. Drag answers false where
// there is nothing to move: the drag is then a tap where it lifted.
type Dragger interface {
	Drag(l surface.Layout, d surface.Drag) (moved bool)
}

// Padder is Pages that may have a notebook of the app's own to be written in, in place of a
// page. Pad answers it, nil where a page is showing; it is asked after each tap.
type Padder interface{ Pad() *Pad }

// Boxer is Pages whose page showing may have boxes to be written in. Boxes answers it, nil
// for one with none; it is asked before the page is drawn.
type Boxer interface {
	Boxes(l surface.Layout) writing.Boxed
}

// Pad is such a notebook: what draws it and what answers a tap on the places of the app's
// own, as writing.Pad has them. Left is called once the reader has left it, unless the run
// is over.
type Pad struct {
	Notebook *notebook.Notebook
	Drawer   func(surface.Layout) writing.Drawer
	Own      func(writing.Spot, *notebook.Notebook) writing.Then
	Left     func()
}

// DragLeast is how far a finger or a pen moves before its lift is a drag.
const DragLeast = 40

// Tablet is what an app runs on, as its composition root hands it over.
type Tablet struct {
	Stock reading.Stock
	// Has reports whether the font has a letter.
	Has    func(rune) bool
	Log    logging.Logger
	Screen writing.Screen
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// Atlas is what differs from one app to the next. Fault titles the screen that
// says the app itself failed. Asks offers Wikipedia where the search finds nothing.
type Atlas struct {
	Fault   string
	Asks    bool
	Desk    Desk
	Pages   Pages
	Painter func(surface.Layout) Painter
}

// kind is what is showing.
type kind int

const (
	// onPage is a page of the app's; the others open over it and Back goes back
	// to it.
	onPage kind = iota
	onBookmarks
	onFind
	onNotes // the list of them
	onArticle
)

// view is what is showing with all it needs to be drawn again as it was left.
type view struct {
	kind  kind
	page  int
	note  string // said until the next tap
	typed string
}

// Loop runs one session. Only its own goroutine touches it; the work beside it
// answers through channels.
type Loop struct {
	t     Tablet
	a     Atlas
	view  view
	spots []atlas.Spot
	shown screens.Showing
	drags <-chan surface.Drag // nil for an app with nothing to drag
	boxes *writing.Boxes      // those of the page showing

	pictures *reader.Loader
	article  reader.Article
	fetcher  *reader.Fetcher
}

// New builds the run loop of a on t.
func New(t Tablet, a Atlas) *Loop {
	read := func(ctx context.Context, w reader.Want) (image.Image, error) {
		return t.Stock.Pictures.Picture(ctx, w.Link)
	}
	l := &Loop{
		t: t, a: a, pictures: reader.NewLoader(read, t.Awake, t.Log), fetcher: reader.NewFetcher(t.Stock, t.Awake, t.Log),
		boxes: writing.NewBoxes(t.Screen, t.After, t.Log),
	}
	if _, ok := a.Pages.(Dragger); ok {
		l.drags = t.Screen.Drags(DragLeast)
	}
	return l
}

// Run shows the atlas until ctx ends, the window closes or the menu closes it.
func (l *Loop) Run(ctx context.Context) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	defer l.guard(func() { l.boxes.Turn(nil) }) // what was written last is saved
	l.draw(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.t.Screen.Closed():
			return
		case <-l.t.Screen.Turns():
			l.draw(ctx)
		case f := <-l.fetcher.Fetched():
			l.guard(func() { l.tookArticle(ctx, f) })
		case b := <-l.pictures.Loaded():
			l.guard(func() { l.tookPictures(ctx, b) })
		case d := <-l.drags:
			if l.drag(ctx, d) {
				return
			}
		case <-l.boxes.Settling:
			l.guard(l.boxes.Settle)
		case <-l.boxes.Saving:
			says := false
			if l.guard(func() { says = l.boxes.Save() }); says {
				l.draw(ctx)
			}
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

// draw shows what is showing in the layout the screen is in.
func (l *Loop) draw(ctx context.Context) {
	l.guard(func() {
		l.boxes.Turn(l.boxed())
		d := l.frame(ctx)
		l.show(d)
		l.boxes.Shown(d.Frame)
	})
}

// boxed is the page showing where it has boxes to write in; nil for none.
func (l *Loop) boxed() writing.Boxed {
	if of, may := l.a.Pages.(Boxer); may && l.view.kind == onPage {
		return of.Boxes(l.t.Screen.Layout())
	}
	return nil
}

func (l *Loop) show(d atlas.Drawn) {
	l.spots = d.Spots
	l.shown.Show(l.session(), d.Frame)
}

// over is the menu over what is showing. The boxes on it are left as they are, since the
// pen taps on the menu.
func (l *Loop) over(ctx context.Context) screens.Over {
	return l.shown.Over(func() { l.guard(func() { l.show(l.frame(ctx)) }) })
}

// frame is what is showing, drawn.
func (l *Loop) frame(ctx context.Context) atlas.Drawn {
	p, desk, v := l.painter(), l.a.Desk, &l.view
	switch v.kind {
	case onBookmarks:
		rows, keeps := desk.Bookmarks()
		return p.Bookmarks(rows, keeps, desk.HasNotes(), v.note, v.page)
	case onFind:
		return p.Find(l.find(), v.page)
	case onNotes:
		return p.Notes(desk.Notes(), v.page)
	case onArticle:
		v.page = l.article.Turn(ctx, l.pictures, nil, l.t.Screen.Layout(), p.Lay, v.page)
		return p.Article(l.article.Reading, l.article.Laid, v.page)
	}
	return l.a.Pages.Page(l.t.Screen.Layout(), l.fetcher.Says(desk.Article()))
}

// painter is the painter for the layout the screen is in now.
func (l *Loop) painter() Painter { return l.a.Painter(l.t.Screen.Layout()) }

// session runs the shared screens on this app's screen.
func (l *Loop) session() screens.Session {
	return screens.Session{
		Screen: l.t.Screen, Drawer: func() screens.Drawer { return l.painter() },
		After: l.t.After, Guard: l.guard, Log: l.t.Log,
	}
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (l *Loop) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			l.fault(fmt.Sprint(p))
		}
	}()
	work()
}

func (l *Loop) fault(detail string) {
	l.t.Log.Printf("panic: %s", detail)
	l.boxes.Fault()
	l.show(l.painter().Message(l.a.Fault, detail))
}
