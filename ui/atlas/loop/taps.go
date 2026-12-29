package loop

import (
	"context"
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/writing"
)

// tap answers a tap; gone reports that the run is over. A tap on nothing is
// ignored. The controls along the foot and the menu answer a little beyond
// their edges too.
func (l *Loop) tap(ctx context.Context, at image.Point) (gone bool) {
	l.guard(l.boxes.Lift)
	s, ok := spots.Hit(l.spots, at, func(act atlas.Act) bool { return act == atlas.Go || act == atlas.Menu })
	if !ok {
		return false
	}
	if s.Act == atlas.Menu {
		l.boxes.Aside(func() { gone = l.menu(ctx, l.over(ctx)) })
	} else {
		faulted := true
		l.guard(func() { gone = l.answer(ctx, s, at) || l.padded(ctx); faulted = false })
		if faulted {
			return false // the screen that says so stays
		}
	}
	if !gone {
		l.draw(ctx)
	}
	return gone
}

// drag moves what is showing, else is a tap where it lifted; gone reports that the run
// is over.
func (l *Loop) drag(ctx context.Context, d surface.Drag) (gone bool) {
	moved := false
	if l.view.kind == onPage {
		l.guard(func() { moved = l.a.Pages.(Dragger).Drag(l.t.Screen.Layout(), d) })
	}
	if !moved {
		return l.tap(ctx, d.To)
	}
	l.draw(ctx)
	return false
}

// answer does what a tap asks; gone reports that the run is over.
func (l *Loop) answer(ctx context.Context, s atlas.Spot, at image.Point) (gone bool) {
	desk, v := l.a.Desk, &l.view
	if s.Act == atlas.Read {
		l.read(ctx)
		return false
	}
	// Whatever was being fetched or said of an article is let go.
	l.fetcher.Forget()
	v.note = ""
	switch s.Act {
	case atlas.Go:
		return l.navigate(ctx, s.At)
	case atlas.Back:
		l.open(onPage)
	case atlas.Turn:
		l.turn(s.At)
	case atlas.Open:
		desk.ShowTile(s.At)
	case atlas.Move:
		desk.Move(s.At)
		l.turn(0) // of the thing moved to
	case atlas.Key:
		l.key(s.At)
	case atlas.Look:
		desk.Look(s.At)
		l.open(onPage)
	case atlas.Ask:
		l.ask(ctx)
	case atlas.Keep:
		v.note = desk.Keep()
	case atlas.Bookmark:
		desk.Return(s.At)
		l.open(onPage)
	case atlas.Remove:
		v.note = desk.Drop(s.At)
	case atlas.AllNotes:
		l.open(onNotes)
	case atlas.OpenNotes:
		desk.OpenNotes(s.At)
		l.open(onPage)
		return l.write(ctx)
	case atlas.Behind:
		l.boxes.Aside(func() { gone = l.figures(ctx) == screens.Gone })
		return gone
	default:
		l.a.Pages.Tap(l.t.Screen.Layout(), s, at)
	}
	return false
}

// open shows k as it is the first time, letting go of what was open before.
func (l *Loop) open(k kind) {
	l.view = view{kind: k}
	l.a.Pages.Leave()
}

// turn goes to another page of what is showing.
func (l *Loop) turn(page int) {
	if l.view.kind == onPage {
		l.a.Pages.Turn(page)
		return
	}
	l.view.page = page
}

// navigate answers a control along the foot of a page.
func (l *Loop) navigate(ctx context.Context, control int) (gone bool) {
	l.open(onPage)
	switch control {
	case atlas.NavContents:
		l.a.Desk.Contents()
	case atlas.NavFirst:
		l.a.Desk.First()
		l.a.Pages.Turn(LastLookedAt)
	case atlas.NavFind:
		l.view.kind = onFind
	case atlas.NavNotes:
		return l.write(ctx)
	case atlas.NavBookmarks:
		l.view.kind = onBookmarks
	}
	return false
}

// key answers a key of the search's keyboard.
func (l *Loop) key(at int) {
	l.view.typed, l.view.page = l.painter().Shell().Lists.Entered(l.view.typed, at), 0
}

// menu shows the corner menu over a page and does what was chosen: the figures' sources go
// back to it as About and the licence do.
func (l *Loop) menu(ctx context.Context, over screens.Over) (gone bool) {
	for {
		c, _ := over(l.session()).MenuWith(ctx, l.t.Info, atlas.MenuAbout, atlas.MenuLicence, nil, nil)
		if c == atlas.MenuFigures {
			if c = l.figures(ctx); c == screens.Back {
				continue
			}
		} else if c == atlas.MenuClose {
			l.t.Log.Printf("closed from the menu")
			return true
		}
		return c == screens.Gone
	}
}

// write opens the notebook of what is showing to be written in until the reader
// leaves it.
func (l *Loop) write(ctx context.Context) (gone bool) {
	gone = l.pad(ctx, Pad{Notebook: l.a.Desk.Write(), Drawer: func(at surface.Layout) writing.Drawer { return l.a.Painter(at).Pad() }})
	l.a.Desk.Wrote()
	return gone
}

// padded has the app's own notebook written in where it has one in place of a page.
func (l *Loop) padded(ctx context.Context) (gone bool) {
	of, may := l.a.Pages.(Padder)
	if !may || l.view.kind != onPage {
		return false
	}
	p := of.Pad()
	if p == nil {
		return false
	}
	if gone = l.pad(ctx, *p); !gone {
		p.Left()
	}
	return gone
}

func (l *Loop) pad(ctx context.Context, p Pad) (gone bool) {
	l.boxes.Aside(func() {
		gone = writing.Pad{
			Screen: l.t.Screen, Session: l.session(), Menu: l.menu, Drawer: p.Drawer, Own: p.Own,
			Fault: func(detail string) *image.RGBA { return l.painter().Message(l.a.Fault, detail).Frame },
		}.Run(ctx, p.Notebook)
	})
	return gone
}
