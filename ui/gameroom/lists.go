package gameroom

import (
	"cmp"
	"fmt"
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"
)

// GamesEach is how many games a page of the list has; PlayersEach how many players.
const GamesEach = 8

func PlayersEach(wide bool) int { return Pick(wide, 4, 7) }

// Games is the list of those kept. thumb draws a game in the room at a row's left, as much of its width as it needs,
// and answers where that ends.
func Games[O any](p *Painter, g *Page, v gamedesk.GamesView[O], thumb func(g *Page, room image.Rectangle, r gamedesk.Row[O]) int) {
	const top, narrowH, listTop, apart, narrowPx, in, high = 148, 110, 278, 14, 38, 20, 14
	w := g.W - 2*gamepage.Margin
	columns := Pick(g.Wide, 2, 1)
	h := Pick(g.Wide, 236, 186)
	g.Titled("Games", p.Name, p.Mark)
	for i, c := range v.Narrowed {
		g.Push(gamepage.Across(rect(gamepage.Margin, top, w, narrowH), len(v.Narrowed), i, apart), gamepage.Choice(c), narrowPx, canvas.SansBold, gamedesk.Narrow, i)
	}
	if v.None != "" {
		g.Tell(v.None, g.W/2, g.H/2, w, saidPx, saidStep, 2, canvas.SansBold, canvas.Middle)
	}
	for i, r := range v.Rows {
		box := gamepage.Across(rect(gamepage.Margin, listTop+i/columns*(h+apart), w, h), columns, i%columns, 20)
		g.Box(box, 4)
		g.Spot(box, gamedesk.OpenGame, r.Game.ID)
		room := image.Rect(box.Min.X+in, box.Min.Y+high, box.Max.X-in, box.Max.Y-high)
		kept(g, r.How, r.Who, r.What, thumb(g, room, r), box)
	}
	p.turns(g, v.Listing, v.Order)
	g.Along(p.Along(gamedesk.GoHome)...)
}

// kept is how a game stands, who plays and what it is, from a place on.
func kept(g *Page, how, who []ink.Words, what string, from int, box image.Rectangle) {
	const beside, in, howPx, whoPx, whatPx = 28, 20, 42, 38, 34
	x, y := from+beside, (box.Min.Y+box.Max.Y)/2
	wide := box.Max.X - x - in
	g.Names(how, x, y-34, wide, howPx, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
	g.Names(who, x, y+18, wide, whoPx, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
	g.Fit(what, x, y+66, wide, whatPx, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
}

// turns are the arrows through a list of several pages with what of it shows.
func (p *Painter) turns(g *Page, l gamedesk.Listing, order string) {
	const up, w, h, px = 112, 140, 96, 38
	if l.Of == 0 {
		return
	}
	y := g.H - gamepage.Foot - up
	g.Say(fmt.Sprintf("%d to %d of %d, %s", l.From+1, l.To, l.Of, order), g.W/2, y+62, g.W-2*(w+2*gamepage.Margin), px, canvas.Sans, canvas.Middle)
	if l.Pages > 1 {
		g.Step(rect(gamepage.Margin, y, w, h), -1, false, l.Page > 0, gamedesk.Turn, l.Page-1)
		g.Step(rect(g.W-gamepage.Margin-w, y, w, h), 1, false, l.Page < l.Pages-1, gamedesk.Turn, l.Page+1)
	}
}

// Players is the list of them, with a note on their ratings.
func (p *Painter) Players(g *Page, v gamedesk.PlayersView, note string) {
	const top, h, step, addW, px, ratePx, restPx, in, right, most = 214, 168, 184, 520, 48, 58, 34, 40, 50, 4
	each := PlayersEach(g.Wide)
	w, l := g.W-2*gamepage.Margin, v.Listing
	g.Titled(v.Title, p.Name, p.Mark)
	g.Say(v.Pool, gamepage.Margin, 192, w, 36, canvas.SansBold, canvas.Start)
	for i, s := range v.Of {
		r := rect(gamepage.Margin, top+i*step, w, h)
		g.Box(r, 4)
		g.Spot(r, gamedesk.OpenPlayer, s.ID)
		g.Names([]ink.Words{s.Name}, r.Min.X+in, r.Min.Y+74, w-420, px, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
		g.Fit(s.Played, r.Min.X+in, r.Min.Y+128, w-420, 38, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
		g.Say(s.Rating, r.Max.X-right, r.Min.Y+80, 300, ratePx, canvas.SansBold, canvas.End)
		g.Say(s.Rated, r.Max.X-right, r.Min.Y+130, 300, restPx, canvas.Sans, canvas.End)
	}
	y := top + min(each, len(v.Of))*step + 10
	if l.Pages > 1 {
		y = top + each*step + 10
		const side, arrowW, arrowH = 280, 110, 100
		g.Step(rect(g.W-gamepage.Margin-side, y, arrowW, arrowH), -1, false, l.Page > 0, gamedesk.Turn, l.Page-1)
		g.Step(rect(g.W-gamepage.Margin-arrowW, y, arrowW, arrowH), 1, false, l.Page < l.Pages-1, gamedesk.Turn, l.Page+1)
		g.Say(fmt.Sprintf("%d to %d of %d", l.From+1, l.To, l.Of), g.W-gamepage.Margin-side-30, y+62, 400, 36, canvas.Sans, canvas.End)
	}
	g.Button(rect(gamepage.Margin, y, addW, buttonH), "Add a player", false, buttonPx, gamedesk.AddPlayer, 0)
	g.Tell(note, gamepage.Margin, y+170, w, 36, 48, most, canvas.Sans, canvas.Start)
	g.Along(p.Along(gamedesk.GoHome)...)
}

// Figures is a table whose columns are so far apart. It answers its lower edge.
func Figures(g *Page, f gamedesk.Figures, x, y, w, apart int) int {
	const row, headPx, namePx, px, right, less, in = 64, 34, 36, 38, 30, 15, 20
	g.Say(f.Title, x, y, w, 42, canvas.SansBold, canvas.Start)
	box := rect(x, y+20, w, row*(len(f.Rows)+1))
	g.Panel(box, 0, 3, theme.White, theme.Black)
	at := func(i int) int { return x + w - right - apart*(len(f.Heads)-1-i) }
	for i, h := range f.Heads {
		g.Fit(h, at(i), y+64, apart-less, headPx, gamepage.Label, canvas.SansBold, theme.Black, canvas.End)
	}
	for i, r := range f.Rows {
		line := y + 128 + i*row
		g.Rule(x, x+w, line-44, 2, theme.Line)
		g.Fit(r.Name, x+in, line, at(0)-apart-x+less, namePx, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
		for j, n := range r.Of {
			g.Say(fmt.Sprint(n), at(j), line, apart-less, px, canvas.Sans, canvas.End)
		}
	}
	return box.Max.Y
}

// Player is the page of one of them, whose two tables have columns so far apart.
func (p *Painter) Player(g *Page, v gamedesk.PlayerView, apart int) {
	const top, foot, slim, broad, between, chart, left = 200, 116, 366, 420, 20, 330, 160
	w := g.W - 2*gamepage.Margin
	col := Pick(g.Wide, (w-gamepage.Margin)/2, w)
	g.Names([]ink.Words{v.Name}, g.W/2, 70, g.W-420, 64, gamepage.Said, canvas.SerifBold, theme.Black, canvas.Middle)
	g.Titled("", p.Name+", a player", p.Mark)
	low := 0
	for i, f := range v.Tables {
		x, y := gamepage.Margin, top
		if g.Wide {
			x += i * (col + gamepage.Margin)
		} else if i > 0 {
			y = low + 64
		}
		low = max(low, Figures(g, f, x, y, col, apart))
	}
	y := low + Pick(g.Wide, 100, 80)
	at := g.H - gamepage.Foot - foot
	g.Say(v.Title, gamepage.Margin, y, w, 42, canvas.SansBold, canvas.Start)
	box := rect(left, y+40, w-left, min(chart, at-y-40-150))
	ratings(g, v, box)
	g.Tell(v.Says, gamepage.Margin, box.Max.Y+96, w, 34, 45, 2, canvas.Sans, canvas.Start)
	button := Pick(len(v.Buttons) > 2, slim, broad)
	for i, b := range v.Buttons {
		g.Button(rect(gamepage.Margin+i*(button+between), at, button, buttonH), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
	g.Along(p.Along(gamedesk.GoHome, gamedesk.GoPlayers)...)
}

// ratings draws a player's rating after each game.
func ratings(g *Page, v gamedesk.PlayerView, box image.Rectangle) {
	const side, dot, px, marksMost = 60, 13, 32, 5
	g.Panel(box, 0, 3, theme.White, theme.Black)
	low, high := v.Ratings[0], v.Ratings[0]
	for _, r := range v.Ratings {
		low, high = min(low, r), max(high, r)
	}
	step := 10
	for (high-low)/step+2 > marksMost {
		step *= 2
	}
	low, high = (low/step)*step, (high/step+1)*step
	at := func(r int) int { return box.Max.Y - (2*(r-low)+step)*box.Dy()/(2*(high-low+step)) }
	for r := low; r <= high; r += step {
		g.Rule(box.Min.X+3, box.Max.X-3, at(r), 2, theme.Line)
		g.Say(fmt.Sprint(r), box.Min.X-14, at(r)+11, 110, px, canvas.Sans, canvas.End)
	}
	var line [][2]float64
	for i, r := range v.Ratings {
		line = append(line, [2]float64{float64(box.Min.X + side + i*(box.Dx()-2*side)/max(1, len(v.Ratings)-1)), float64(at(r))})
	}
	g.Polyline(line, 6, Same(theme.Black))
	for i, q := range line {
		g.Disc(q[0], q[1], dot, theme.Black)
		g.Disc(q[0], q[1], dot-5, theme.Cyan)
		says := "start"
		if n := v.First + i; n > 0 {
			says = fmt.Sprintf("%s %d", cmp.Or(v.Each, "game"), n)
		}
		g.Say(says, int(q[0]), box.Max.Y+42, 180, px, canvas.Sans, canvas.Middle)
	}
}
