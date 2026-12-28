// Package atlas draws what every atlas's screens share: the head and the foot of
// a page, the corner menu, lists, the search, notes, the page of every figure of a
// thing and the words, rows and buttons a page of an app's own is made of. Each
// frame comes with the places on it that answer a tap. An app's painter embeds the
// Painter here and its sheet the Sheet; package loop runs them.
package atlas

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
)

// The corner menu's buttons, top to bottom.
const (
	MenuFigures = iota
	MenuAbout
	MenuLicence
	MenuClose
	MenuBack
	MenuButtons
)

// The controls along the foot of a page: NavFirst goes to the page its subject
// opens on.
const (
	NavContents = iota
	NavFirst
	NavFind
	NavNotes
	NavBookmarks
	NavBack // out of a question
)

// Margin is the empty edge at each side of a screen; Side that of a portrait
// page's words, which leaves them SideRoom.
const (
	Margin   = 40
	Side     = 60
	SideRoom = 1500
)

// Between is the space between two buttons of a row.
const Between = 24

// Type sizes in pixels: sentences, buttons and figures are LongPx or more; what is
// smaller labels a drawing, notes, counts or credits.
const (
	AppPx     = 120
	NamePx    = 68
	TitlePx   = 64
	TilePx    = 62
	CountPx   = 60
	ReadPx    = 52
	KindPx    = 50
	FigurePx  = 46
	LongPx    = 44
	LabelPx   = 42
	SmallPx   = 40
	KeyPx     = 38
	AxisPx    = 34
	AppNamePx = 32
	LeastPx   = 30
)

// LongStep is from one line of LongPx to the next.
const LongStep = 56

// The head of every page: the icon, the title over the app's name and the rule
// beneath them.
const (
	TitleY    = 68
	AppNameY  = 112
	KindY     = 80
	HeadRule  = 128
	KindLeft  = 180
	KindRight = 60 // from the right edge, in portrait
	headSide  = 100
	headLeft  = 44
	headTop   = 14
)

// PageTop is where what stands under a page's head starts.
const PageTop = 150

// The foot of every page.
const (
	footTall = 156 // from the rule over the controls to the frame's foot
	navDrop  = 40
	creditUp = 24
	menuBars = 64
	barUp    = 176 // from that rule up to the buttons that turn pages
	wideFoot = 1284
	tallFoot = 1842
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Column is where words and figures go: from X, Room wide, their title on the
// baseline TitleY.
type Column struct{ X, Room, TitleY int }

// Geometry is what the pages of every atlas share in one layout. The embedded one
// is the shared screens'; Reader the shared story page as the article and the
// lists use it.
type Geometry struct {
	screens.Geometry
	Reader screens.Geometry

	NavRule, NavY, CreditY int
	MenuControl            image.Rectangle
	Icon                   image.Rectangle
	// WholeLeads is for an app whose rows of ways to other pages break before their letters are made
	// smaller (Leads).
	WholeLeads bool
	// EvenButtons is for an app whose buttons between the arrows are as wide as each other wherever the
	// last has room for what comes of asking for an article (Stepped).
	EvenButtons bool

	Lists   Lists
	Figures Figures
	Pager   Pager
	Notes   Notes
}

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	g := Geometry{Geometry: screens.For(l, MenuButtons)}
	g.NavRule = g.Height - footTall
	g.NavY, g.CreditY = g.NavRule+navDrop, g.NavRule-creditUp
	g.MenuControl = rect(g.Width-Margin-menuBars, g.NavY, menuBars, screens.FootHeight)
	g.Icon = rect(headLeft, headTop, headSide, headSide)
	g.Reader = g.Paged(Margin, g.NavRule-barUp, 0)
	g.lists()
	g.figures()
	g.notes()
	return g
}

// Wide reports whether g is the landscape layout.
func (g Geometry) Wide() bool { return g.Width > g.Height }

// Room is the width between the margins.
func (g Geometry) Room() int { return g.Width - Margin - Margin }

// Foot is the lowest a page's own parts reach: the credit is under it.
func (g Geometry) Foot() int { return g.CreditY - LeastPx }

// ListFoot is where a list over the pager ends.
func (g Geometry) ListFoot() int {
	const over = 16
	return g.Pager.Earlier.Min.Y - over
}

// Row is n buttons side by side.
func Row(x, y, w, h, n int) (out []image.Rectangle) {
	each := (w - (n-1)*Between) / n
	for i := range n {
		out = append(out, rect(x+i*(each+Between), y, each, h))
	}
	return out
}

// Rows are boxes that fill r, so many in each row.
func Rows(r image.Rectangle, across ...int) (out []image.Rectangle) {
	h := (r.Dy() - (len(across)-1)*Between) / len(across)
	for i, n := range across {
		out = append(out, Row(r.Min.X, r.Min.Y+i*(h+Between), r.Dx(), h, n)...)
	}
	return out
}

// Grid is places side by side in rows, apart from each other, that fill r.
func Grid(r image.Rectangle, across, down, apart int) (out []image.Rectangle) {
	w, h := (r.Dx()-(across-1)*apart)/across, (r.Dy()-(down-1)*apart)/down
	for i := range across * down {
		out = append(out, rect(r.Min.X+i%across*(w+apart), r.Min.Y+i/across*(h+apart), w, h))
	}
	return out
}

// Ends are the places of an arrow at each end of r.
func Ends(r image.Rectangle, w int) (left, right image.Rectangle) {
	return image.Rect(r.Min.X, r.Min.Y, r.Min.X+w, r.Max.Y), image.Rect(r.Max.X-w, r.Min.Y, r.Max.X, r.Max.Y)
}

// Tile is a subject's on the front page: its drawing over its name's baseline.
type Tile struct {
	Box, Art image.Rectangle
	NameY    int
}

// Tiles are those in boxes: the drawings inside from each edge and words over the
// foot, the names nameUp from it.
func Tiles(boxes []image.Rectangle, inside, words, nameUp int) (out []Tile) {
	for _, b := range boxes {
		art := b.Inset(inside)
		art.Max.Y = b.Max.Y - words
		out = append(out, Tile{Box: b, Art: art, NameY: b.Max.Y - nameUp})
	}
	return out
}

// Lists is where a list's parts sit: the button over the bookmarks and the halves
// it shares with a second, a list's rows and the search's over its keys.
type Lists struct {
	Action      image.Rectangle
	Halves      [2]image.Rectangle
	Rows, Found []image.Rectangle
	Typed       image.Rectangle
	Keys        []keys.Key
}

// letters are the rows of the search's board: names may have figures in them.
var letters = []string{"1234567890", "qwertyuiop", "asdfghjkl", "zxcvbnm"}

func (g *Geometry) lists() {
	const (
		actionH   = 110
		rowHeight = 150
		gap       = 20
	)
	across := 1
	if g.Wide() {
		across = 2
	}
	bar := g.Reader.StoryBack.Min.Y - gap
	l := &g.Lists
	l.Action = rect(Margin, PageTop, g.Room(), actionH)
	halves := Grid(l.Action, len(l.Halves), 1, gap)
	l.Halves = [2]image.Rectangle(halves)
	for y := l.Action.Max.Y + gap; y+rowHeight <= bar; y += rowHeight {
		l.Rows = append(l.Rows, rect(Margin, y, g.Room(), rowHeight))
	}
	l.Typed = l.Action
	board := bar - keys.Tall(letters)
	l.Keys = keys.Board(image.Pt(Margin, board), g.Room(), letters)
	for y := l.Typed.Max.Y + gap; y+rowHeight <= board; y += rowHeight {
		l.Found = append(l.Found, Grid(rect(Margin, y, g.Room(), rowHeight), across, 1, Margin)...)
	}
}

// Pager is the arrows between the pages of a long list with the place between
// them; the buttons go in Rest.
type Pager struct {
	Earlier, Later image.Rectangle
	Place          Column // X is its middle
	Rest           image.Rectangle
}

// Buttons are n side by side after the arrows.
func (p Pager) Buttons(n int) []image.Rectangle {
	return Row(p.Rest.Min.X, p.Rest.Min.Y, p.Rest.Dx(), p.Rest.Dy(), n)
}

// Figures is the page of every figure of a thing: its columns, each from its top,
// which is their TitleY, to Foot.
type Figures struct {
	Name    Column // with the symbol at its right end
	UnderY  int
	Columns []Column
	Foot    int
}

// figures places both.
func (g *Geometry) figures() {
	const (
		top, apart        = 280, 60
		arrowW, arrowH    = 130, 96
		later, rest       = 420, 590
		place, room, down = 275, 280, 64
		overPager         = 22
	)
	x, w, y, columns := Margin, g.Room(), wideFoot, 2
	if !g.Wide() {
		x, w, y, columns = Side, SideRoom, tallFoot, 1
	}
	g.Pager = Pager{
		Earlier: rect(x, y, arrowW, arrowH), Later: rect(x+later, y, arrowW, arrowH),
		Place: Column{X: x + place, Room: room, TitleY: y + down}, Rest: rect(x+rest, y, w-rest, arrowH),
	}
	g.Figures = Figures{Name: Column{X: x, Room: w, TitleY: 206}, UnderY: 262, Foot: y - overPager}
	each := (w - (columns-1)*apart) / columns
	for i := range columns {
		g.Figures.Columns = append(g.Figures.Columns, Column{X: x + i*(each+apart), Room: each, TitleY: top})
	}
}

// Notes is the list of everything written.
type Notes struct {
	Rows           []image.Rectangle
	Words          int // how much of a row its words take
	Earlier, Later image.Rectangle
	PlaceY         int
}

func (g *Geometry) notes() {
	const words, apart, w, h, placeDown = 480, 20, 150, 100, 66
	r, step, foot := rect(Margin, PageTop, g.Room(), 1120), 280, wideFoot
	if !g.Wide() {
		r, step, foot = rect(Side, PageTop, SideRoom, 1680), 330, tallFoot
	}
	g.Notes = Notes{Words: words, Earlier: rect(r.Min.X, foot, w, h), Later: rect(r.Max.X-w, foot, w, h), PlaceY: foot + placeDown}
	for y := r.Min.Y; y+step <= r.Max.Y; y += step {
		g.Notes.Rows = append(g.Notes.Rows, rect(r.Min.X, y, r.Dx(), step-apart))
	}
}
