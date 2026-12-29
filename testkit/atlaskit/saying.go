// Package atlaskit is what the atlases' tests share: a painter whose frames say
// what was drawn, a rig that taps and turns a running atlas and the checks that a
// page holds all of its words. Only test files may import it.
package atlaskit

import (
	"image"
	"strings"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"
)

// Places are those the last frame drawn answers taps in: a page's and a
// notebook's.
type Places struct {
	Page testkit.Places[atlas.Act]
	Pad  testkit.Places[writing.Act]
}

// Saying draws the pages every atlas has with the places on them, their frames
// saying what was drawn in place of the drawing. A test's painter embeds it beside
// the app's own and passes the app's pages through Said.
type Saying struct {
	of     *atlas.Painter
	places *Places
}

// Says is the Saying of p that notes its places.
func Says(p *atlas.Painter, places *Places) Saying { return Saying{of: p, places: places} }

func (p Saying) frame(format string, args ...any) *image.RGBA {
	g := p.of.Shell()
	return testkit.Frame(g.Width, g.Height, format, args...)
}

// Said is d saying what it is in place of its drawing.
func (p Saying) Said(d atlas.Drawn, format string, args ...any) atlas.Drawn {
	p.places.Page.Set(d.Spots)
	d.Frame = p.frame(format, args...)
	return d
}

// Message is the screen that says something in words.
func (p Saying) Message(title, detail string) atlas.Drawn {
	return p.Said(p.of.Message(title, detail), "message %s: %s", title, detail)
}

// Figures is a page of every figure of a thing.
func (p Saying) Figures(h words.Head, of words.Figures, page int, says string) atlas.Drawn {
	return p.Said(p.of.Figures(h, of, page, says), "sheet %s: %s", of.Name, says)
}

// Bookmarks is a page of them.
func (p Saying) Bookmarks(rows []words.Listed, keeps, written bool, note string, page int) atlas.Drawn {
	return p.Said(p.of.Bookmarks(rows, keeps, written, note, page), "bookmarks %d, page %d, keeps %v, notes %v: %s", len(rows), page, keeps, written, note)
}

// Find is the search.
func (p Saying) Find(of words.Search, page int) atlas.Drawn {
	var names []string
	for _, r := range of.Rows {
		names = append(names, r.Name)
	}
	return p.Said(p.of.Find(of, page), "find %q, page %d: %s%s%s", of.Typed, page, strings.Join(names, ", "), of.None, of.Says)
}

// Article is a page of one.
func (p Saying) Article(r reading.Reading, l screens.StoryLayout, page int) atlas.Drawn {
	return p.Said(p.of.Article(r, l, page), "article %s %d/%d", r.Topic.Title, page, l.Pages())
}

// Notes is a page of everything written.
func (p Saying) Notes(of []words.Written, page int) atlas.Drawn {
	var names []string
	for _, n := range of {
		names = append(names, n.Name)
	}
	return p.Said(p.of.Notes(of, page), "notes %s, page %d", strings.Join(names, ", "), page)
}

// Menu, About and Licence are the corner menu and what it opens.
func (p Saying) Menu(under *image.RGBA) *image.RGBA      { return p.frame("menu over %s", under.Pix) }
func (p Saying) About(screens.About) *image.RGBA         { return p.frame("about") }
func (p Saying) Licence(v story.View, _ int) *image.RGBA { return p.frame("licence %s", v.Title) }

// Pad draws notebooks as they are, their frames saying what was drawn.
func (p Saying) Pad() writing.Drawer { return p.Writes(p.of.Pad()) }

// Writes is Pad for what draws an app's own notebooks.
func (p Saying) Writes(of writing.Drawer) writing.Drawer { return pad{of, p} }

type pad struct {
	writing.Drawer
	on Saying
}

func (p pad) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	d := p.Drawer.Page(n, l)
	p.on.places.Pad.Set(d.Spots)
	d.Frame = p.on.frame("notebook %s, %d strokes: %s", n.Title, len(n.Page().Layer().Strokes), n.Note())
	return d
}

func (p pad) Part(frame *image.RGBA, n *notebook.Notebook, l writing.Look, part image.Rectangle) writing.Drawn {
	d := p.Drawer.Part(image.NewRGBA(frame.Rect), n, l, part)
	p.on.places.Pad.Set(d.Spots)
	return d
}
