package gamepage

import (
	"image/color"
	"math"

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

// Grid draws tools two to a row, each with its sign over its name, the last row ending over foot. It answers where
// they begin.
func (p *Page[A]) Grid(x, foot, w int, of ...Tool[A]) int {
	const tall, step, over, gap, sign, word, px = 108, 118, 104, 12, 38, 95, 34
	rows := (len(of) + 1) / 2
	top := foot - over - rows*step
	for i, t := range of {
		r := Across(screens.Rect(x, top+i/2*step, w, tall), 2, i%2, gap)
		p.Panel(r, corner, edge, theme.White, theme.Black)
		m := (r.Min.X + r.Max.X) / 2
		p.Draw(t.Sign, m, r.Min.Y+sign, theme.Black)
		p.Fit(t.Label, m, r.Min.Y+word, r.Dx()-gap, px, Label, canvas.SansBold, theme.Black, canvas.Middle)
		p.Spot(r, t.Act, 0)
	}
	return top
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
	Halves // of a draw
	Moves
	Pass
	Turned
	Next
	Rules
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
	Halves:   {5, []pts{arc(0, 0, 25, 0, 360)}, []pts{arc(0, 0, 25, 90, 270)}},
	Moves:    {6, []pts{{{-28, -20}, {-18, -20}}, {{-8, -20}, {28, -20}}, {{-28, 0}, {-18, 0}}, {{-8, 0}, {28, 0}}, {{-28, 20}, {-18, 20}}, {{-8, 20}, {28, 20}}}, nil},
	Pass:     {6, []pts{{{-28, 0}, {14, 0}}}, []pts{{{30, 0}, {8, -16}, {8, 16}}}},
	Turned:   {5, []pts{arc(0, 0, 24, 200, 340), arc(0, 0, 24, 20, 160)}, []pts{{{32, -14}, {12, -10}, {27, 6}}, {{-32, 14}, {-12, 10}, {-27, -6}}}},
	Next:     {5, nil, []pts{{{-22, -24}, {24, 0}, {-22, 24}}}},
	Rules:    {4, []pts{{{-24, -28}, {24, -28}, {24, 28}, {-24, 28}, {-24, -28}}, {{-13, -12}, {13, -12}}, {{-13, 0}, {13, 0}}, {{-13, 12}, {13, 12}}}, nil},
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
