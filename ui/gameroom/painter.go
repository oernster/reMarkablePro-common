// Package gameroom draws the pages that every board game's app has: the front page, a game with its players beside
// the board, the lists, a player, a name being written, the rows of a new game, the looks and how to play. An app
// draws its board, its pieces and what is its own.
package gameroom

import (
	"image"
	"image/color"
	"maps"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"
)

// What every page here is drawn with.
type (
	Page = gamepage.Page[gamedesk.Act]
	Tool = gamepage.Tool[gamedesk.Act]
)

// Drawn is a frame with what answers a tap on it. Cut are words that had no room and Box is where a name is
// written, on the page that has one.
type Drawn struct {
	Frame *image.RGBA
	Spots []spots.Spot[gamedesk.Act]
	Cut   []string
	Box   *writing.Box
}

// Kit is how an app's pages are made up. Left and Room are where the column beside a board begins with how wide it
// is. Tall has a game upright without a head for the sake of its board; Grid has its tools two to a row. Tools are
// those of the app's own acts, else other names for the usual ones.
type Kit struct {
	Name, Motto string
	Mark        image.Image
	Left, Room  int
	Tall, Grid  bool
	Tools       map[gamedesk.Act]Tool
}

// Painter draws in one layout. One goroutine uses it, as it does the fonts.
type Painter struct {
	*screens.Painter
	Kit
	Fonts  *canvas.Fonts
	layout surface.Layout
	shared screens.Geometry
}

// New is the painter of a layout.
func New(f *canvas.Fonts, l surface.Layout, k Kit) *Painter {
	all := maps.Clone(tools)
	maps.Copy(all, k.Tools)
	k.Tools = all
	g := screens.For(l, 0)
	return &Painter{Painter: screens.NewPainter(g, f), Kit: k, Fonts: f, layout: l, shared: g}
}

// Called is what the app is called.
func (p *Painter) Called() string { return p.Name }

var tools = map[gamedesk.Act]Tool{
	gamedesk.GoHome:      {Sign: gamepage.Home, Label: "Home"},
	gamedesk.TakeBack:    {Sign: gamepage.TakeBack, Label: "Take back"},
	gamedesk.TryMove:     {Sign: gamepage.Try, Label: "Try a move"},
	gamedesk.Pause:       {Sign: gamepage.Pause, Label: "Pause"},
	gamedesk.Resign:      {Sign: gamepage.Resign, Label: "Resign"},
	gamedesk.GoGames:     {Sign: gamepage.List, Label: "Games"},
	gamedesk.Notes:       {Sign: gamepage.Pencil, Label: "Notes"},
	gamedesk.PlayTried:   {Sign: gamepage.Tick, Label: "Play this move"},
	gamedesk.LeaveTrying: {Sign: gamepage.Cross, Label: "Back to the game"},
	gamedesk.GoPlayers:   {Sign: gamepage.Person, Label: "Players"},
	gamedesk.Rematch:     {Sign: gamepage.Again, Label: "Rematch"},
}

// Along are the tools of some acts.
func (p *Painter) Along(acts ...gamedesk.Act) (out []Tool) {
	for _, a := range acts {
		t := p.Tools[a]
		t.Act = a
		out = append(out, t)
	}
	return out
}

// Begin is an empty page; Ends makes it a frame. note is said over the foot of a page that has no better place.
func (p *Painter) Begin() *Page { return gamepage.New(p.Fonts, p.layout, gamedesk.Menu) }

func (p *Painter) Ends(g *Page, note string, box *writing.Box) Drawn {
	if note != "" {
		const px, up = 34, 14 // over the foot's line
		g.Fit(note, g.W/2, g.H-gamepage.Foot-up, g.W-2*gamepage.Margin, px, gamepage.Label, canvas.SansBold, theme.Black, canvas.Middle)
	}
	return Drawn{Frame: g.Img, Spots: g.Spots, Cut: g.Cut, Box: box}
}

const corner = 76 // from the right edge to the middle of the menu's bars

// Fault is a page that says that the app itself failed; its corner still opens the menu.
func (p *Painter) Fault(title, detail string) Drawn {
	g := p.Begin()
	g.Bars(g.W-corner, g.H-gamepage.Foot/2)
	box := g.Spots[0].Box
	return Drawn{Frame: p.Painter.Fault(title, detail, box), Spots: g.Spots}
}

// Menu is the shared screens in this layout with a menu of labels.
func (p *Painter) Menu(labels []string) screens.Drawer {
	s := shown{Painter: p.Painter, at: p.shared, labels: labels}
	s.at.Menu = screens.MenuRows(image.Pt(p.shared.Width, p.shared.Height), len(labels))
	return s
}

type shown struct {
	*screens.Painter
	at     screens.Geometry
	labels []string
}

func (s shown) Shared() screens.Geometry { return s.at }

func (s shown) Menu(under *image.RGBA) *image.RGBA { return s.Painter.Menu(under, s.labels) }

func (s shown) Story(v story.View, n int) *image.RGBA {
	return s.Painter.Story(v, n, screens.BackLabel)
}

func (s shown) Licence(v story.View, n int) *image.RGBA { return s.Story(v, n) }

// Notes draws the notebook of a game.
func (p *Painter) Notes() writing.Drawer {
	const side = 120
	at := screens.Rect(p.shared.Width-corner-side/2, p.shared.Height-gamepage.Foot/2-side/2, side, side)
	return writing.New(writing.For(p.shared, at), p.Fonts)
}

// Both are an app's painters, one for each layout.
type Both[P any] struct{ landscape, portrait P }

// Pair makes them.
func Pair[P any](of func(surface.Layout) P) Both[P] {
	return Both[P]{of(surface.Landscape), of(surface.Portrait)}
}

// For is the painter of a layout.
func (b Both[P]) For(l surface.Layout) P {
	if l == surface.Portrait {
		return b.portrait
	}
	return b.landscape
}

// Upright is the width a page upright has between its margins.
const Upright = 1540

// Pick is the first of two on a page on its side, the second on one upright.
func Pick[T any](wide bool, a, b T) T {
	if wide {
		return a
	}
	return b
}

// Same is one colour for the whole of a line.
func Same(c color.Color) func(int) color.Color { return func(int) color.Color { return c } }

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// rows are what a name is typed with.
var rows = []string{"1234567890", "qwertyuiop", "asdfghjkl'", "zxcvbnm"}

// Naming is the page a name is written on, with the plate it will show on, whose piece an app draws. It answers the
// box to write in, none where the name is typed.
func (p *Painter) Naming(g *Page, v gamedesk.NamingView, under string, piece func(image.Rectangle)) *writing.Box {
	const top, boxH, line, toolsTop, toolW, namePx, headPx = 240, 400, 100, 664, 420, 96, 44
	w := min(g.W-2*gamepage.Margin, Upright)
	x := (g.W - w) / 2
	g.Titled(v.Title, p.Name, p.Mark)
	area := rect(x, top, w, boxH)
	b := &writing.Box{Sheet: writing.Sheet{Area: area, Scale: 1}, Look: writing.BoxLook{Px: namePx, Step: namePx, Most: 1, Inside: 60, Rule: line, Over: 10}}
	if v.Types {
		const keysTop = 790
		g.Say("Type the name", x, 214, w, headPx, canvas.SansBold, canvas.Start)
		keys.Typed(g.Canvas, area, v.Name.Typed, namePx)
		of := keys.Board(image.Pt(x, keysTop), w, rows)
		keys.Draw(g.Canvas, of)
		for i, k := range of {
			g.Spot(k.Box, gamedesk.Key, i)
		}
		b = nil
	} else {
		const plateTop = 904
		g.Say("Write the name with the pen", x, 214, w, headPx, canvas.SansBold, canvas.Start)
		g.Box(area, 5)
		b.Fill(g.Img, p.Fonts, v.Name, area)
		g.Say("On the player's plate", x, 880, w, 40, canvas.SansBold, canvas.Start)
		g.Seat(rect(x, plateTop, seatW, seatH), gamepage.Plate{Name: v.Name, Under: under}, piece)
		g.Tell("The name is kept as it was written. A typed name is kept as text. Either can be changed later.", x, 1134, w, 36, 48, 2, canvas.Sans, canvas.Start)
	}
	g.Button(rect(x+toolW+20, toolsTop, toolW, buttonH), Pick(v.Types, "Write it instead", "Type it instead"), false, buttonPx, gamedesk.TypeName, 0)
	if !v.Name.Empty() {
		g.Button(rect(x, toolsTop, toolW, buttonH), "Rub out", false, buttonPx, gamedesk.ClearName, 0)
	}
	Start(g, "Keep", gamedesk.KeepName)
	g.Along(p.Along(gamedesk.GoHome, gamedesk.GoPlayers)...)
	return b
}

// Written draws part of the box a name is written in again.
func (p *Painter) Written(frame *image.RGBA, b writing.Box, w ink.Words, part image.Rectangle) {
	b.Fill(frame, p.Fonts, w, part)
}

// Typed is what key i of the page a name is typed on enters.
func (p *Painter) Typed(i int) (types string, deletes bool) {
	k := keys.Board(image.Point{}, screens.ShortSide, rows)[i]
	return k.Types, k.Does == keys.Delete
}
