package atlas

import (
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
)

// Abreast is where a few things stand side by side: a column for each, its photograph over its
// name; beside the photographs the place of a question, under them the rows.
type Abreast struct {
	Side    image.Rectangle
	Heads   []image.Rectangle // the photographs
	NameY   int               // the first baseline of the names
	Foot    int               // of the rows
	Air     int               // the most between two rows
	AddTall int               // the button that adds one
}

// Abreast are the places of n things whose photographs are so tall.
func (g Geometry) Abreast(n, photo, air int) Abreast {
	const left, nameDown, add = 220, 48, 130
	x, w := g.Across()
	return Abreast{
		Side: rect(x, PageTop, left, photo), Heads: Grid(rect(x+left, PageTop, w-left, photo), n, 1, 0),
		NameY: PageTop + photo + nameDown, Foot: g.End(), Air: air, AddTall: add,
	}
}

// Standing is one of those side by side: what shows it, which needs no Box, its name and the word
// for what it is where that has to be said, empty where not.
type Standing struct {
	Shown
	Name, Tag string
}

// Abreast draws some things side by side; a tap on one asks for act with its place. question
// stands beside them, empty for none; where there is a place left, add is the button in it, if
// it has a label. Of rows, which say less from one to the next, the first that have room are drawn.
func (s *Sheet) Abreast(from *Photographs, of []Standing, rows [][]atlas.Compared, at Abreast, act Act, question string, add Button) {
	const (
		inside, aside = 10, 12
		px, line      = SmallPx, 46 // of a name
		overRows      = 22          // the first rule over where a line more would stand
	)
	shown, names, deep := make([]Shown, len(of)), make([][]string, len(of)), 0
	tall := func(i int) int {
		if of[i].Tag != "" {
			return len(names[i]) + 1
		}
		return len(names[i])
	}
	for i, o := range of {
		shown[i] = o.Shown
		shown[i].Box = image.Rect(at.Heads[i].Min.X+inside, at.Heads[i].Min.Y, at.Heads[i].Max.X-inside, at.Heads[i].Max.Y)
		names[i] = s.Broken(o.Name, at.Heads[i].Dx()-aside-aside, px, canvas.SansBold)
		deep = max(deep, tall(i))
	}
	s.Photographs(from, false, false, shown...)
	top := at.NameY + deep*line - overRows
	for i, o := range of {
		head, y := at.Heads[i], at.NameY
		for _, l := range names[i] {
			s.Shrunk(l, image.Pt(head.Min.X+aside, y), head.Dx()-aside-aside, canvas.SansBold, canvas.Start, px, LeastPx)
			y += line
		}
		if o.Tag != "" {
			s.Tag(o.Tag, image.Pt(head.Min.X+aside, y), LeastPx)
		}
		head.Max.Y = top
		s.Spot(head, act, i)
	}
	if len(of) < len(at.Heads) && add.Label != "" {
		r := at.Heads[len(of)].Inset(inside)
		mid := r.Min.Y + r.Dy()/2
		r.Min.Y, r.Max.Y = mid-at.AddTall/2, mid+at.AddTall/2
		s.Pressed([]image.Rectangle{r}, add)
	}
	s.asked(question, at.Side)
	s.rowsAbreast(rows, at, top)
}

// asked draws a question in a narrow place.
func (s *Sheet) asked(question string, r image.Rectangle) {
	const px, step = KeyPx, 48
	if question == "" {
		return
	}
	for i, l := range s.Broken(question, r.Dx(), px, canvas.SansBold) {
		s.Label(l, image.Pt(r.Min.X, r.Min.Y+(i+1)*step), r.Dx(), px, canvas.SansBold, canvas.Start)
	}
}

func (s *Sheet) rowsAbreast(rows [][]atlas.Compared, at Abreast, top int) {
	table := Table{Names: at.Side, Columns: at.Heads, Air: at.Air, Rows: image.Rect(at.Side.Min.X, top, at.Heads[len(at.Heads)-1].Max.X, at.Foot)}
	table.Names.Max.X += signWide // no sign stands beside these names
	for i, some := range rows {
		if i == len(rows)-1 || s.Holds(some, table) {
			s.Compared(some, table)
			return
		}
	}
}
