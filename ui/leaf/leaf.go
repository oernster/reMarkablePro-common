// Package leaf lays out the pages of application/leaves and draws them. A page is columns of blocks; each
// block is measured in the real font, the words of a column are as large as lets all of it fit and the
// drawings take the room that is left.
package leaf

import (
	"image"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Does is what a tap in a place of a page asks for: a Spot's At is one of Drawn's Acts.
const Does = atlas.Own

// Where a page stands. Its buttons are under it; a page without any goes on down to where they would
// end.
const (
	top       = atlas.PageTop
	wideEnd   = 1262
	tallEnd   = 1822
	footDown  = 22 // from the end of a page to its buttons
	footTall  = 96
	footApart = 16
	arrowWide = 110
	between   = 44 // between columns

	creditClear = 18 // how much higher the buttons stand over a credit of two lines
)

// Drawn is a frame with what its places do.
type Drawn struct {
	atlas.Drawn
	Acts []Action
	Pens []Penned
}

// Action answers what a tap at a pixel of a place does.
type Action func(at image.Point) leaves.Act

// Painter draws the leaves of an app in one layout. It is the shared painter too.
type Painter struct {
	*atlas.Painter
	motto       string
	photographs *atlas.Photographs
	widths      map[wordKey]float64
	has         func(rune) bool // the letters the font has
	fonts       *canvas.Fonts
}

// New is a painter of layout l for the app about describes, whose motto stands on its front page.
func New(l surface.Layout, fonts *canvas.Fonts, about screens.About, motto string, from atlas.Pictures) *Painter {
	return &Painter{
		Painter: atlas.New(atlas.For(l), fonts, about, atlas.Firsts{}), motto: motto,
		photographs: atlas.NewPhotographs(from), widths: map[wordKey]float64{}, has: atlas.Has(fonts), fonts: fonts,
	}
}

// setter is a page being set.
type setter struct {
	*atlas.Sheet
	p     *Painter
	acts  []Action
	pens  []Penned
	later []atlas.Shown // photographs, which are read side by side at the end
	small []atlas.Shown
	edges []image.Rectangle // lines round some of them
}

// does makes a box do an act; nothing where the act is none.
func (s *setter) does(r image.Rectangle, act leaves.Act) {
	if act.Does() {
		s.answers(r, func(image.Point) leaves.Act { return act })
	}
}

func (s *setter) answers(r image.Rectangle, act Action) {
	s.Spot(r, Does, len(s.acts))
	s.acts = append(s.acts, act)
}

// place is does for one that is drawn as a control or a button of the shared sheet: its act with At.
func (s *setter) place(act leaves.Act) (atlas.Act, int) {
	if act.Kind == leaves.Reads {
		return atlas.Read, 0
	}
	s.acts = append(s.acts, func(image.Point) leaves.Act { return act })
	return Does, len(s.acts) - 1
}

func (s *setter) finished(d atlas.Drawn) Drawn { return Drawn{Drawn: d, Acts: s.acts, Pens: s.pens} }

// pictures draws the photographs that were put off.
func (s *setter) pictures() {
	s.Photographs(s.p.photographs, true, false, s.small...)
	s.Photographs(s.p.photographs, false, false, s.later...)
	for _, r := range s.edges {
		s.Outline(r, shotEdge, theme.Black)
	}
}

// Leaf draws a page. head is what the desk says of it; from is the first row showing of its list; says
// is what came of asking for its article.
func (p *Painter) Leaf(of leaves.Leaf, head worded.Head, from int, says string) Drawn {
	s := &setter{Sheet: p.Head(head), p: p}
	g := p.Shell()
	each, end := of.Listing.Tall, tallEnd
	if g.Wide() {
		each, end = of.Listing.Wide, wideEnd
	}
	part := leaves.Part{Pages: 1}
	if each > 0 {
		part = leaves.PartOf(of.Listing.Rows, each, from)
	}
	if of.Clear && !g.Wide() && len(of.Foot) > 0 && len(s.Broken(of.Credit, g.Room(), atlas.LeastPx, canvas.Sans)) > 1 {
		end -= creditClear
	}
	foot := image.Rect(atlas.Margin, end+footDown, g.Width-atlas.Margin, end+footDown+footTall)
	if !of.Arrows && part.Pages == 1 && len(of.Foot) == 0 {
		end += footTall
	}
	if g.Wide() {
		s.columns(of.Wide, float64(foot.Min.X), top, float64(foot.Dx()), float64(end-top), between, 0)
	} else {
		s.column(of.Tall, float64(foot.Min.X), top, float64(foot.Dx()), float64(end-top), 0)
	}
	s.foot(foot, of, part, each, says)
	s.pictures()
	first := []atlas.Control{atlas.Contents}
	if of.Middle.Label != "" {
		act, at := s.place(of.Middle.Act)
		first = append(first, atlas.Control{Label: of.Middle.Label, Sign: atlas.ToList.Sign, Act: act, At: at})
	}
	return s.finished(s.Controls(head, first...))
}

// foot draws the buttons under a page: the arrows of its list or to its neighbours stand at the ends.
func (s *setter) foot(r image.Rectangle, of leaves.Leaf, part leaves.Part, each int, says string) {
	buttons, before, after := of.Foot, of.Before, of.After
	arrows := of.Arrows
	if part.Pages > 1 {
		arrows, before, after = true, leaves.Act{}, leaves.Act{}
		turn := func(page int) leaves.Act { return leaves.Act{Kind: turns, By: page * each} }
		if part.Page > 0 {
			before = turn(part.Page - 1)
		}
		if part.Page < part.Pages-1 {
			after = turn(part.Page + 1)
		}
	}
	if arrows {
		s.arrow(image.Rect(r.Min.X, r.Min.Y, r.Min.X+arrowWide, r.Max.Y), -1, before)
		s.arrow(image.Rect(r.Max.X-arrowWide, r.Min.Y, r.Max.X, r.Max.Y), 1, after)
		r.Min.X, r.Max.X = r.Min.X+arrowWide+footApart, r.Max.X-arrowWide-footApart
	}
	n := len(buttons)
	if part.Pages > 1 {
		n++
	}
	if n == 0 {
		return
	}
	boxes := atlas.Grid(r, n, 1, footApart)
	for i, b := range buttons {
		if b.Act.Kind == leaves.Reads {
			s.ReadIt(boxes[i], says)
			continue
		}
		s.button(boxes[i], b)
	}
	if part.Pages > 1 {
		s.Word(strconv.Itoa(part.Page+1)+" of "+strconv.Itoa(part.Pages), boxes[n-1])
	}
}

// button draws a button; one that does nothing says what is chosen.
func (s *setter) button(r image.Rectangle, b leaves.Button) {
	act, at := s.place(b.Act)
	before := s.Spots
	s.Choice(r, b.Label, b.On, act, at)
	if !b.Act.Does() {
		s.Spots = before
	}
}

// turns is the kind of an act that shows another page of the list: By is its first row. Only this
// package makes one and only Pages answers it.
const turns leaves.Kind = -1

// arrow draws an arrow, grey where it does nothing.
func (s *setter) arrow(r image.Rectangle, points int, act leaves.Act) {
	screens.Arrow(s.Canvas, r, float64(points), act.Does())
	s.does(r, act)
}

// Front draws the front page: the thing of the day beside the tiles, over them on a tall page. It has room for one
// tile more than the grid holds.
func (p *Painter) Front(of leaves.Front) Drawn {
	const (
		apart, up, over    = 16, 214, 146 // over is where it starts; up is what is under the tiles
		dayWide, dayTall   = 600, 440
		inside, noteDown   = 26, 38
		notePx, noteInside = 30, 30
	)
	s := &setter{Sheet: p.HeadedOver(p.Name(), p.motto), p: p}
	g := p.Shell()
	area := image.Rect(atlas.Margin, over, g.Width-atlas.Margin, g.Height-up)
	all, day, across, down := area, area, 4, 3
	if g.Wide() {
		day.Max.X = day.Min.X + dayWide
		area.Min.X = day.Max.X + apart
	} else {
		day.Max.Y = day.Min.Y + dayTall
		area.Min.Y = day.Max.Y + apart
		across, down = down, across
	}
	low, tiles, more := area.Max.Y, of.Tiles, len(of.Tiles) > across*down
	if more {
		tiles = tiles[:across*down]
	}
	if of.Second.Heading == "" {
		if more {
			var given image.Rectangle
			day, given = givenUp(day, area, across, down, apart, g.Wide())
			s.tile(of.Tiles[len(tiles)], given, len(tiles))
		}
		s.day(of, day, g.Wide(), more, inside)
		s.does(day, leaves.To(of.Link))
	} else {
		area = s.twoDays(of, all, g.Wide(), more, apart)
		if more {
			under := area
			under.Min.Y = low - stripHigh
			area.Max.Y = under.Min.Y - apart
			s.strip(of.Tiles[len(tiles)], under, len(tiles))
		}
	}
	boxes := atlas.Grid(area, across, down, apart)
	for i, t := range tiles {
		box := boxes[i]
		if i == len(tiles)-1 {
			box.Max.X = area.Max.X
		}
		s.tile(t, box, i)
	}
	s.pictures()
	s.fit(of.Note, float64(g.Width)/2, float64(low+noteDown), float64(g.Width-noteInside-noteInside), notePx, notePx, leaves.Plain, leaves.Middle, theme.Black)
	return s.finished(s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks))
}

// day draws the thing of the day in its box, its photograph smaller where the box gave up a part of itself.
func (s *setter) day(of leaves.Front, box image.Rectangle, wide, gave bool, inside int) {
	const (
		headPx, namePx, tallNamePx = 42, 56, 60
		edge, beside               = 14, 30
		headDown, under            = 60, 88 // from the box's top to its heading and to what is under that
	)
	low, pictureWide := 420, 560.0
	if gave {
		low, pictureWide = 250, 420
	}
	s.Outline(box, screens.ButtonEdge, theme.Black)
	x, y, w := float64(box.Min.X+inside), float64(box.Min.Y), float64(box.Dx()-inside-inside)
	name, said := leaves.Name{Name: of.Name, Under: of.Under, Px: namePx}, leaves.Say{Words: of.Words}
	if wide {
		s.fit(of.Heading, x+w/2, y+headDown, w, headPx, atlas.LeastPx, leaves.Bold, leaves.Middle, theme.Black)
		s.brief(x, y+under, w, float64(box.Dy())-under-edge, said, leaves.Shot{Picture: of.Picture, Low: low, Bare: true, Weight: 1}, name)
		return
	}
	name.Px = tallNamePx
	room := rectOf(float64(box.Min.X+edge), y+edge, pictureWide, float64(box.Dy()-edge-edge))
	at := inBox(of.Picture, room)
	at = at.Sub(image.Pt(at.Min.X-room.Min.X, 0)) // at the left of its room
	s.photo(of.Picture, at)
	x = float64(at.Max.X + beside)
	w = float64(box.Max.X-inside) - x
	s.fit(of.Heading, x, y+headDown, w, headPx, atlas.LeastPx, leaves.Bold, leaves.Start, theme.Black)
	s.brief(x, y+under, w, float64(box.Dy())-under-edge, said, name)
}

// brief draws a column with a passage under it, which is left out where not even its first sentence fits.
func (s *setter) brief(x, y, w, h float64, last leaves.Say, over ...leaves.Block) {
	first := last
	first.Words = last.Words[:min(1, len(last.Words))]
	if needed(s.pieces(append(over[:len(over):len(over)], first)), w, leastPx) <= h {
		over = append(over, last)
	}
	s.column(over, x, y, w, h, 0)
}

// tile draws a subject's tile.
func (s *setter) tile(t leaves.Tile, box image.Rectangle, i int) {
	const (
		side, over, words = 20, 18, 148 // round the drawing; words is all that is not it
		nameUp, countUp   = 66, 20
		namePx, countPx   = 50, 36
	)
	s.Outline(box, screens.ButtonEdge, theme.Black)
	s.marks(t.Draw, float64(box.Min.X+side), float64(box.Min.Y+over), float64(box.Dx()-side-side), float64(box.Dy()-words))
	x, room := float64(box.Min.X+box.Max.X)/2, float64(box.Dx()-side-side)
	s.fit(t.Name, x, float64(box.Max.Y-nameUp), room, namePx, atlas.LeastPx, leaves.Bold, leaves.Middle, theme.Black)
	s.fit(t.Count, x, float64(box.Max.Y-countUp), room, countPx, atlas.LeastPx, leaves.Plain, leaves.Middle, theme.Black)
	s.Spot(box, atlas.Open, i)
}
