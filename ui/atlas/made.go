package atlas

import (
	"fmt"
	"image"
	"image/color"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// MadeTints fill a country by how many of a collection were made there.
var MadeTints = theme.Tints{{Least: 1, Col: theme.Yellow, Words: "1"}, {Least: 2, Col: theme.Orange, Words: "2 to 9"}, {Least: 10, Col: theme.Red, Words: "10 or more"}, {Col: theme.White, Words: "none"}}

// The maps of the page of where the things were made, the At of MadeActs.Map.
const (
	TheWorld = iota
	TheNear
)

// MadeActs are what the page asks an app for. The comment says what a Spot's At is.
type MadeActs struct {
	Map   Act // which of the maps
	Land  Act // the place of a country in the list
	Thing Act // the place of a thing among all
	List  Act // 0 for the countries, 1 for what is on no map
}

// MadePlaces is where the parts of that page sit: the two maps, their key and the words with the
// list under them, in columns down to Foot.
type MadePlaces struct {
	World, Near image.Rectangle
	Key         image.Point // the baseline of its first word's colour
	Words       Column
	Columns     []Column // TitleY is not used: the list starts under the words
	Foot        int
	// Turns is where the arrows of a long list are at the foot; empty where they are beside its title.
	Turns image.Rectangle
}

// Rooms are the sizes of its maps.
func (c MadePlaces) Rooms() atlas.MadeRooms {
	return atlas.MadeRooms{World: c.World.Size(), Near: c.Near.Size()}
}

// Made is where they are in a layout.
func (g Geometry) Made() (c MadePlaces) {
	const (
		apart, keyDown, wordsDown = 16, 32, 88
		turnTall, turnOver        = 90, 20
	)
	maps := func(x, y, w, world, near int) {
		c.World = rect(x, y, w, world)
		c.Near = rect(x, c.World.Max.Y+apart, w, near)
	}
	list := func(x, y, w int) {
		c.Key, c.Words = image.Pt(x, y+keyDown), Column{X: x, Room: w, TitleY: y + wordsDown}
	}
	if g.Wide() {
		const x, w = 1380, 740
		maps(Margin, PageTop, 1300, 486, 610)
		list(x, PageTop, w)
		c.Columns = []Column{{X: x, Room: w}}
		c.Turns = rect(x, g.End()-turnTall, w, turnTall)
		c.Foot = c.Turns.Min.Y - turnOver
		return c
	}
	const between = 40
	maps(Side, PageTop, SideRoom, 540, 456)
	list(Side, 1188, SideRoom)
	w := (SideRoom - between) / 2
	c.Columns = []Column{{X: Side, Room: w}, {X: Side + w + between, Room: w}}
	c.Foot = g.End()
	return c
}

// Made draws where the things were made: the maps with a page of the list beside them, below 0
// that with the thing last looked at, over the buttons that change the list.
func (s *Sheet) Made(of atlas.MadePage, at MadePlaces, acts MadeActs, page int) {
	const (
		px, step, most         = AxisPx, 43, 8
		titlePx                = LabelPx
		titleDown, noteDown    = 34, 84 // under the last line of the words
		listDown, turnUp, tall = 62, 54, 70
	)
	s.madeMap(at.World, of.World, FarBorder, Asks{acts.Map, TheWorld}, &of.Part)
	s.madeMap(at.Near, of.Near, NearBorder, Asks{acts.Map, TheNear}, nil)
	s.TintKey(MadeTints, at.Key.X, at.Key.Y, at.Words.Room)
	y := s.Para(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, most, px, step)
	title := y + titleDown
	top := y + listDown
	if of.Note != "" {
		top += s.Para(of.Note, image.Pt(at.Words.X, y+noteDown), at.Words.Room, most, px, step) - y - noteDown
	}
	pages, first := s.madeColumns(of, at, top)
	if page < 0 {
		page = first
	}
	page = min(page, len(pages)-1)
	room := at.Words.Room
	if len(pages) > 1 {
		turns := at.Turns
		if turns.Empty() { // beside the title
			last := at.Columns[len(at.Columns)-1]
			turns = image.Rect(last.X, title-turnUp, last.X+last.Room, title-turnUp+tall)
			room = last.X - at.Words.X
		}
		s.madeTurns(turns, page, len(pages))
	}
	s.Label(of.Title, image.Pt(at.Words.X, title), room, titlePx, canvas.SansBold, canvas.Start)
	act := acts.Thing
	if of.Countries {
		act = acts.Land
	}
	for i, rows := range pages[page] {
		c := at.Columns[i]
		c.TitleY = top
		for _, r := range rows {
			c.TitleY = s.madeRow(c, r, act)
		}
	}
	s.Pressed(s.g.Along(2), Button{Label: "Countries", On: of.Countries, Act: acts.List}, Button{Label: "Not on the map", On: of.OffMap, Act: acts.List, At: 1})
}

// madeMap draws one of the maps, its countries filled by how many of the things were made
// there, the one that is listed with a thick border.
func (s *Sheet) madeMap(r image.Rectangle, of atlas.MadeMap, border float32, asks Asks, part *atlas.MapPart) {
	lands := s.Mapped(r, of.Chart, border, func(code string) color.RGBA { return MadeTints.Counted(of.Chart.Counts[code]) })
	for _, l := range lands {
		if l.Code == of.Chart.Here && of.Numbered.Counts[l.Code] > 0 {
			s.Encircled(r, l)
		}
	}
	if part != nil {
		s.Part(r, of.Chart, *part)
	}
	for _, code := range s.NumberEvery(r, of.Numbered, lands) {
		s.Cut = append(s.Cut, "the number of "+code)
	}
	s.Spot(r, asks.Act, asks.At)
}

// madeTurns draws the arrows of a long list with the page between them; before the first comes
// the last.
func (s *Sheet) madeTurns(r image.Rectangle, page, pages int) {
	const wide, down = 110, 13
	earlier, later := Ends(r, wide)
	s.Arrow(earlier, -1, true, Turn, (page+pages-1)%pages)
	s.Arrow(later, 1, true, Turn, (page+1)%pages)
	s.Label(fmt.Sprintf("Page %d of %d", page+1, pages), image.Pt((earlier.Max.X+later.Min.X)/2, r.Min.Y+r.Dy()/2+down), later.Min.X-earlier.Max.X, KeyPx, canvas.Sans, canvas.Middle)
}

// The sizes of a line of the list. Aside is what the sign that it opens takes of its room.
const (
	madeGoesOn                = " \u2026" // after words that are cut
	madePx, madeSmall         = 36, LeastPx + 2
	madeNameStep, madeStep    = 40, 38
	madeAside                 = 44
	madeDown, madeGap         = 34, 22
	madeLeast, madeUnderLines = 72, 2
)

// madeWords are a row's lines: its name in one line, else in two smaller ones, cut where it needs more.
func (s *Sheet) madeWords(r atlas.MadeRow, w int) (name []string, px int, under []string, tall int) {
	room := w - madeAside
	short := room - s.WidthOf(madeGoesOn, madeSmall, canvas.SansBold)
	name, px = []string{r.Name}, madePx
	if s.WidthOf(r.Name, px, canvas.SansBold) > room {
		name, px = s.Broken(r.Name, room, madeSmall, canvas.SansBold), madeSmall
		if len(name) > 2 {
			name = s.Broken(r.Name, short, madeSmall, canvas.SansBold)
			name = []string{name[0], name[1] + madeGoesOn}
		}
	}
	if r.Under != "" {
		under = s.Broken(r.Under, room, madeSmall, canvas.Sans)
		if len(under) > madeUnderLines {
			under = s.Broken(r.Under, short, madeSmall, canvas.Sans)
			under = append(under[:madeUnderLines-1], under[madeUnderLines-1]+madeGoesOn)
		}
	}
	return name, px, under, max(madeLeast, madeNameStep*len(name)+madeStep*len(under)+madeGap)
}

// madeColumns are the rows on each page, a page a list of columns, with the page of the first to show.
func (s *Sheet) madeColumns(of atlas.MadePage, at MadePlaces, top int) (pages [][][]atlas.MadeRow, first int) {
	y := at.Foot
	for i, r := range of.Rows {
		col := len(pages) - 1
		w := at.Columns[0].Room
		_, _, _, tall := s.madeWords(r, w)
		if y+tall > at.Foot+madeGap/2 {
			if col < 0 || len(pages[col]) == len(at.Columns) {
				pages, col = append(pages, nil), col+1
			}
			pages[col], y = append(pages[col], nil), top
		}
		here := pages[col]
		here[len(here)-1] = append(here[len(here)-1], r)
		if i == of.First {
			first = col
		}
		y += tall
	}
	if len(pages) == 0 {
		pages = append(pages, nil)
	}
	return pages, first
}

// madeRow draws a line of the list, which opens what it is of; it answers where the next starts.
func (s *Sheet) madeRow(c Column, r atlas.MadeRow, act Act) int {
	const (
		alone, up, over   = 6, 10, 2
		tip, reach, thick = 10, 14, 5
	)
	name, px, under, tall := s.madeWords(r, c.Room)
	room, end := c.Room-madeAside, c.TitleY+tall-up
	y := c.TitleY + madeDown
	if len(under) == 0 {
		y += alone
	}
	if r.Count != "" {
		s.Label(r.Count, image.Pt(c.X+room, y), room, KeyPx, canvas.SansBold, canvas.End)
	}
	for _, l := range name {
		s.Label(l, image.Pt(c.X, y), room, px, canvas.SansBold, canvas.Start)
		y += madeNameStep
	}
	for _, l := range under {
		s.Label(l, image.Pt(c.X, y-over), room, madeSmall, canvas.Sans, canvas.Start)
		y += madeStep
	}
	x, mid := float64(c.X+c.Room-tip), float64(c.TitleY+end)/2
	screens.Strokes(s.Canvas, theme.Black, thick, [][2]float64{{x - reach, mid - reach}, {x, mid}, {x - reach, mid + reach}})
	s.Ruled(c.X, c.X+c.Room, end)
	s.Spot(image.Rect(c.X, c.TitleY, c.X+c.Room, end), act, r.At)
	return c.TitleY + tall
}
