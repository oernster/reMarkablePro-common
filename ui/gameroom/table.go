package gameroom

import (
	"image"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"
)

// Sizes on a game's page.
const (
	saidPx, saidStep  = 44, 54
	keyPx, keyStep    = 30, 40
	buttonH, buttonPx = 100, 40
	stepH             = 96
	seatH, seatStep   = 160, 176
	seatW, seatApart  = 762, 778
	seatsTop          = 146
)

// Seater draws the plate of seat i.
type Seater func(g *Page, r image.Rectangle, i int)

// Plate is a plate of a desk's as a page draws it.
func Plate(s gamedesk.Plate) gamepage.Plate {
	return gamepage.Plate{Name: s.Name, Under: s.Under, More: s.More, Clock: s.Clock, Tag: s.Tag, Strong: s.Tag != ""}
}

// Table draws all of a game's page but the board, which the app has drawn: on its side in the column beside it, else
// over it and under it. It answers what is left of that column.
func (p *Painter) Table(g *Page, v gamedesk.Table, seat Seater, along []Tool) (from, to int) {
	if g.Wide {
		return p.beside(g, v, seat, along)
	}
	if v.Trying { // upright its buttons are tools and the way home is through the game
		along = along[1:]
		for _, b := range v.Buttons {
			t := p.Along(b.Act)[0]
			along = append(along, Tool{Sign: t.Sign, Label: b.Label, Act: b.Act})
		}
		v.Buttons = nil
	}
	if p.Tall {
		p.tall(g, v, seat)
	} else {
		p.over(g, v, seat)
	}
	g.Along(along...)
	return 0, 0
}

func (p *Painter) beside(g *Page, v gamedesk.Table, seat Seater, along []Tool) (from, to int) {
	const top, tall, words, title, titlePx, info, infoPx = 26, 96, 20, 74, 50, 116, 32
	left, right := p.Left, p.Left+p.Room
	x := g.Mark(p.Mark, left, top, tall) + words
	g.Say(v.Title, x, title, right-x, titlePx, canvas.SerifBold, canvas.Start)
	g.Fit(v.Info, x, info, right-x, infoPx, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	for i := range v.Plates {
		seat(g, rect(left, seatsTop+i*seatStep, p.Room, seatH), i)
	}

	const saidOver, mostSaid, afterSaid, buttonStep, buttonGap, mostKey = 58, 4, 34, 114, 20, 5
	px := saidPx
	for _, less := range []int{saidPx - 1, saidPx - 2} { // where that saves a line
		if len(g.Wrapped(v.Said, p.Room, mostSaid, less, canvas.SansBold)) < len(g.Wrapped(v.Said, p.Room, mostSaid, px, canvas.SansBold)) {
			px = less
		}
	}
	y := g.Tell(v.Said, left, seatsTop+len(v.Plates)*seatStep+saidOver, p.Room, px, saidStep, mostSaid, canvas.SansBold, canvas.Start) + 2
	if v.Trying || v.Steps > 0 || len(v.Buttons) > 0 {
		y += buttonGap - 2 - saidPx/2
	}
	if v.Steps > 0 {
		Steps(g, v, rect(left, y, p.Room, stepH))
		y += stepH + afterSaid + keyPx/2
	}
	for _, b := range v.Buttons {
		g.Button(rect(left, y, p.Room, buttonH), b.Label, b.Strong, buttonPx, b.Act, b.At)
		y += buttonStep
	}
	if len(v.Buttons) > 0 {
		y += afterSaid
	}
	for _, s := range []string{v.Beside, v.Key} {
		if s != "" {
			y = g.Tell(s, left, y, p.Room, keyPx, keyStep, mostKey, canvas.Sans, canvas.Start) + keyStep/4
		}
	}
	const foot, bars, barsRight = 1590, 1550, 40
	if p.Grid {
		to = g.Grid(left, foot, p.Room, along...)
	} else {
		to = foot - gamepage.ToolStep*(len(along)+1)
		g.Down(left, to, p.Room, along...)
	}
	g.Bars(right-barsRight, bars)
	if y -= keyStep - keyPx; y > to {
		g.Cut = append(g.Cut, "the column beside the board is too full")
	}
	return y, to
}

func (p *Painter) over(g *Page, v gamedesk.Table, seat Seater) {
	const said, saidLarge, below, key, keyFirst, keyDown = 374, 46, 418, 1984, 1962, 38
	g.Titled(v.Title, v.Info, p.Mark)
	for i := range v.Plates {
		seat(g, rect(gamepage.Margin+i*seatApart, seatsTop, seatW, seatH), i)
	}
	g.Fit(v.Said, g.W/2, said, Upright, saidLarge, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	across(g, v, below)
	says := strings.TrimSpace(v.Beside + " " + v.Key)
	if g.StyledWidth(says, keyPx, canvas.Sans) <= Upright {
		g.Fit(says, g.W/2, key, Upright, gamepage.Said, keyPx, canvas.Sans, theme.Black, canvas.Middle)
	} else {
		g.Tell(says, g.W/2, keyFirst, Upright, keyPx, keyDown, 2, canvas.Sans, canvas.Middle)
	}
}

// tall is a page upright without a head: the board takes its room.
func (p *Painter) tall(g *Page, v gamedesk.Table, seat Seater) {
	const top, high, said, large, key, keyLarge, below, info = 14, 136, 194, 40, 1862, 32, 1888, 1930
	for i := range v.Plates {
		seat(g, rect(gamepage.Margin+i*seatApart, top, seatW, high), i)
	}
	g.Fit(v.Said, g.W/2, said, Upright, large, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	says := strings.TrimSpace(v.Beside + " " + v.Key)
	if says == "" {
		says = v.Info
	}
	g.Fit(says, g.W/2, key, Upright, keyLarge, keyPx, canvas.Sans, theme.Black, canvas.Middle)
	across(g, v, below)
	if v.Steps == 0 && len(v.Buttons) == 0 && says != v.Info {
		g.Fit(v.Info, g.W/2, info, Upright, gamepage.Said, keyPx, canvas.Sans, theme.Black, canvas.Middle)
	}
}

// across are the buttons of a page upright, side by side.
func across(g *Page, v gamedesk.Table, y int) {
	const single, aside = 520, 300
	if v.Steps > 0 {
		Steps(g, v, rect(gamepage.Margin+aside, y, Upright-2*aside, stepH))
	}
	if len(v.Buttons) == 1 {
		b := v.Buttons[0]
		g.Button(rect((g.W-single)/2, y, single, buttonH), b.Label, b.Strong, buttonPx, b.Act, b.At)
		return
	}
	for i, b := range v.Buttons {
		g.Button(gamepage.Across(rect(gamepage.Margin, y, Upright, buttonH), len(v.Buttons), i, 20), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
}

// Steps are the arrows through a game that ended: to its start, back, on and to its end.
func Steps(g *Page, v gamedesk.Table, r image.Rectangle) {
	for i, s := range []struct {
		way, to int
		end     bool
	}{{-1, 0, true}, {-1, v.Step - 1, false}, {1, v.Step + 1, false}, {1, v.Steps, true}} {
		leads := v.Step > 0
		if s.way > 0 {
			leads = v.Step < v.Steps
		}
		g.Step(gamepage.Across(r, 4, i, 14), s.way, s.end, leads, gamedesk.Step, s.to)
	}
}

// Paused covers the board while the clocks stand. Of more than two players there are two to a row.
func (p *Painter) Paused(g *Page, v gamedesk.Table, seat Seater) {
	const (
		down, bar, tall, off                    = 30, 44, 90, 50 // the sign, its place in hundredths of the page
		title, titlePx, said, saidPx            = 200, 64, 270, 40
		seats, seatsLeft, across, plateW        = 330, 720, 740, 700
		button, buttonW, buttonTall, buttonSize = 560, 660, 110, 50
		why, whyPx, step                        = 740, 38, 130
	)
	g.Titled(v.Title, v.Info, p.Mark)
	m, y := g.W/2, g.H*down/100
	for _, x := range []int{m - off, m + off} {
		g.Fill(rect(x-bar/2, y-tall, bar, 2*tall), theme.Black)
	}
	g.Say("Paused", m, y+title, g.W, titlePx, canvas.SerifBold, canvas.Middle)
	g.Say(v.Said, m, y+said, Upright, saidPx, canvas.Sans, canvas.Middle)
	for i := range v.Plates {
		seat(g, rect(m-seatsLeft+i%2*across, y+seats+i/2*seatStep, plateW, seatH), i)
	}
	y += (len(v.Plates) - 1) / 2 * seatStep
	for i, b := range v.Buttons {
		g.Button(rect(m-buttonW/2, y+button+i*step, buttonW, buttonTall), b.Label, b.Strong, buttonSize, b.Act, b.At)
	}
	if v.Beside != "" {
		g.Say(v.Beside, m, y+why+(len(v.Buttons)-1)*step, Upright, whyPx, canvas.Sans, canvas.Middle)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}
