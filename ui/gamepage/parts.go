package gamepage

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Tool is something to do at the foot of a page or beside a board: a sign with its name.
type Tool[A any] struct {
	Sign  Sign
	Label string
	Act   A
}

const (
	toolPx   = 40
	signRoom = 84 // a tool's sign with the space round it
	barsLeft = 76 // from the right edge to the middle of the menu's bars
	barsW    = 120
	barsH    = 110
)

// Bars draws the corner that opens the menu about a place.
func (p *Page[A]) Bars(x, y int) {
	r := screens.Rect(x-barsW/2, y-barsH/2, barsW, barsH)
	screens.MenuControl(p.Canvas, r)
	p.Spot(r, p.Menu, 0)
}

// Along draws tools along the foot of the page with the menu's corner.
func (p *Page[A]) Along(of ...Tool[A]) {
	const most, least, inset, sign, word = 160, 10, 12, 28, 76
	top := p.H - Foot
	p.Rule(0, p.W, top, 3, theme.Black)
	p.Bars(p.W-barsLeft, top+Foot/2)
	room, all := make([]int, len(of)), 0
	for i, t := range of {
		room[i] = signRoom + p.StyledWidth(t.Label, toolPx, canvas.Sans)
		all += room[i]
	}
	gap := min(most, (p.W-barsLeft-barsW-all)/max(1, len(of)))
	if gap < least {
		p.Cut = append(p.Cut, "the foot of the page is too full")
	}
	x, y := Margin, top+Foot/2
	for i, t := range of {
		p.Draw(t.Sign, x+sign, y, theme.Black)
		p.Say(t.Label, x+word, y+screens.LabelDrop(toolPx), room[i], toolPx, canvas.Sans, canvas.Start)
		p.Spot(screens.Rect(x-least, top+inset, room[i]+2*least, Foot-2*inset), t.Act, 0)
		x += room[i] + gap
	}
}

// ToolStep is how far apart tools under each other are.
const ToolStep = 104

// Down draws tools under each other, w wide.
func (p *Page[A]) Down(x, y, w int, of ...Tool[A]) {
	const tall, sign, word = 94, 56, 108
	for i, t := range of {
		r := screens.Rect(x, y+i*ToolStep, w, tall)
		p.Panel(r, corner, edge, theme.White, theme.Black)
		mid := r.Min.Y + tall/2
		p.Draw(t.Sign, x+sign, mid, theme.Black)
		p.Say(t.Label, x+word, mid+screens.LabelDrop(toolPx), w-word-corner, toolPx, canvas.SansBold, canvas.Start)
		p.Spot(r, t.Act, 0)
	}
}

// Plate is a player beside a board: who it is with a line under it, the clock where there is one and a tag such
// as "to move". Strong is the one that stands out.
type Plate struct {
	Name              ink.Words
	Under, Clock, Tag string
	Strong            bool
}

// Seat draws a plate in r; piece draws what the player plays with in a square of it.
func (p *Page[A]) Seat(r image.Rectangle, s Plate, piece func(image.Rectangle)) {
	const (
		wide, slim, broad   = 600, 34, 62 // over so wide a plate the piece may be larger
		gapLeft, gapWords   = 14, 28
		strong, plain       = 9, 3
		namePx, clockPx     = 46, 50
		clockRoom           = 170
		tagW, tagH, tagPx   = 146, 46, 30
		tagRoom             = tagW + 18 // so that the words beside it stand clear
		tagRight, tagBottom = 16, 16
		clockRight          = 22
	)
	width, less := float64(plain), broad
	if s.Strong {
		width = strong
	}
	if r.Dx() > wide {
		less = slim
	}
	p.Box(r, width)
	k := r.Dy() - less
	at := screens.Rect(r.Min.X+gapLeft, r.Min.Y+(r.Dy()-k)/2, k, k)
	piece(at)
	left, room := at.Max.X+gapLeft, r.Max.X-at.Max.X-gapLeft-corner-corner/2
	nameRoom, underRoom := room, room
	if s.Clock != "" {
		nameRoom -= clockRoom
		p.Say(s.Clock, r.Max.X-clockRight, r.Min.Y+r.Dy()*46/100, clockRoom, clockPx, canvas.SansBold, canvas.End)
	}
	if s.Tag != "" {
		underRoom -= tagRoom
		tag := screens.Rect(r.Max.X-tagRight-tagW, r.Max.Y-tagBottom-tagH, tagW, tagH)
		p.Panel(tag, corner, 1, theme.Black, theme.Black)
		p.Fit(s.Tag, tag.Min.X+tagW/2, tag.Max.Y-18, tagW-corner/2, tagPx, Label, canvas.SansBold, theme.White, canvas.Middle)
	}
	p.Names([]ink.Words{s.Name}, left, r.Min.Y+r.Dy()*43/100, nameRoom, namePx, Said, canvas.SansBold, theme.Black, canvas.Start)
	p.Fit(s.Under, left, r.Min.Y+r.Dy()*78/100, underRoom, Said, Label, canvas.Sans, theme.Black, canvas.Start)
}

// The menu over the corner of a page.
const (
	menuW, menuRow, menuOff = 620, 120, 24
	menuPx, menuIn          = 44, 50
)

// MenuRows are where n of the menu's buttons sit on a page of a size, over its lower right corner.
func MenuRows(page image.Point, n int) (out []image.Rectangle) {
	x, y := page.X-menuW-menuOff, page.Y-menuRow*n-menuOff
	for i := range n {
		out = append(out, screens.Rect(x, y+i*menuRow, menuW, menuRow))
	}
	return out
}

// Menu draws the menu over a frame.
func Menu(f *canvas.Fonts, frame *image.RGBA, labels []string) {
	c := canvas.Over(f, frame)
	rows := MenuRows(frame.Bounds().Size(), len(labels))
	c.Panel(image.Rectangle{Min: rows[0].Min, Max: rows[len(rows)-1].Max}, corner, edge+edge, theme.White, theme.Black)
	for i, r := range rows {
		if i > 0 {
			c.Fill(image.Rect(r.Min.X, r.Min.Y-1, r.Max.X, r.Min.Y+2), theme.Black)
		}
		c.StyledText(labels[i], r.Min.X+menuIn, r.Min.Y+menuRow/2+screens.LabelDrop(menuPx), menuPx, canvas.SansBold, theme.Black, canvas.Start)
	}
}

// Sign is a small drawing beside a tool's name.
type Sign int

const (
	Home Sign = iota
	TakeBack
	Try
	Pause
	Resign
	Pencil
	Again
	Tick
	Cross
	List
	Person
)

type pts = [][2]float64

func arc(x, y, r, from, to float64) (out pts) {
	const step = 10
	for d := from; d <= to; d += step {
		a := d * math.Pi / 180
		out = append(out, [2]float64{x + r*math.Cos(a), y + r*math.Sin(a)})
	}
	return out
}

// signs are lines of a width and filled shapes about the middle.
var signs = map[Sign]struct {
	width  float64
	lines  []pts
	filled []pts
}{
	Home:     {5, []pts{{{-28, 2}, {0, -26}, {28, 2}}, {{-19, -4}, {-19, 26}, {19, 26}, {19, -4}}}, nil},
	TakeBack: {5, []pts{{{26, 22}, {26, -8}, {-18, -8}}}, []pts{{{-32, -8}, {-8, -26}, {-8, 10}}}},
	Try:      {5, []pts{{{-24, 26}, {-24, -24}}, {{-24, 6}, {13, -17}}, arc(20, -20, 7, 0, 360)}, nil},
	Pause:    {11, []pts{{{-11, -20}, {-11, 20}}, {{11, -20}, {11, 20}}}, nil},
	Resign:   {5, []pts{{{-20, 28}, {-20, -28}}}, []pts{{{-20, -28}, {26, -14}, {-20, 2}}}},
	Pencil:   {5, []pts{{{-24, 26}, {-18, 6}, {16, -28}, {28, -16}, {-6, 18}, {-24, 26}}}, nil},
	Again:    {5, []pts{arc(0, 0, 22, -40, 250)}, []pts{{{30, -30}, {28, -2}, {4, -14}}}},
	Tick:     {9, []pts{{{-28, 0}, {-10, 20}, {28, -22}}}, nil},
	Cross:    {8, []pts{{{-20, -20}, {20, 20}}, {{-20, 20}, {20, -20}}}, nil},
	List:     {7, []pts{{{-26, -18}, {26, -18}}, {{-26, 0}, {26, 0}}, {{-26, 18}, {26, 18}}}, nil},
	Person:   {5, []pts{arc(0, -14, 10, 0, 360), arc(0, 28, 22, 180, 360)}, nil},
}

// Draw draws a sign about a place.
func (p *Page[A]) Draw(s Sign, x, y int, col color.Color) {
	of := signs[s]
	moved := func(l pts) (out pts) {
		for _, q := range l {
			out = append(out, [2]float64{q[0] + float64(x), q[1] + float64(y)})
		}
		return out
	}
	for _, l := range of.lines {
		p.Polyline(moved(l), of.width, func(int) color.Color { return col })
	}
	for _, l := range of.filled {
		p.Polygon(moved(l), col)
	}
}
