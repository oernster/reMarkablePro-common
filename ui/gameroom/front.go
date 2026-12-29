package gameroom

import (
	"image"
	"math"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"
)

const frontTop = 150

// Tile is a way to another page from the front, with a picture over its name.
type Tile struct {
	Name, Under string
	Act         gamedesk.Act
	Mark        func(g *Page, r image.Rectangle)
}

// Front is the first page: a panel for the game to go on with, else for a new one, beside the ways to the others.
// Of an odd number of tiles the first is as wide as two. It answers the panel.
func (p *Painter) Front(g *Page, act gamedesk.Act, tiles []Tile) image.Rectangle {
	const space, apart = 20, 20
	g.Titled(p.Name, p.Motto, p.Mark)
	low := g.H - gamepage.Foot - space
	r := Pick(g.Wide, image.Rect(gamepage.Margin, frontTop, 1000, low), rect(gamepage.Margin, frontTop, Upright, 860))
	rest := Pick(g.Wide, image.Rect(1020, frontTop, 2120, low), image.Rect(gamepage.Margin, frontTop+880, gamepage.Margin+Upright, low))
	g.Box(r, 5)
	g.Spot(r, act, 0)

	odd := len(tiles) % 2
	rows := (len(tiles) + 1) / 2
	w, h := (rest.Dx()-apart)/2, (rest.Dy()-(rows-1)*apart)/rows
	for i, t := range tiles {
		at, tw := i+odd, w
		if i == 0 && odd == 1 {
			at, tw = 0, rest.Dx()
		}
		box := rect(rest.Min.X+at%2*(w+apart), rest.Min.Y+at/2*(h+apart), tw, h)
		g.Box(box, 4)
		g.Spot(box, t.Act, 0)
		t.Mark(g, rect(box.Min.X+24, box.Min.Y+20, tw-48, h-148))
		m := (box.Min.X + box.Max.X) / 2
		g.Say(t.Name, m, box.Max.Y-72, tw, 50, canvas.SansBold, canvas.Middle)
		g.Fit(t.Under, m, box.Max.Y-24, tw-30, 36, gamepage.Label, canvas.Sans, theme.Black, canvas.Middle)
	}
	g.Along()
	return r
}

// Tiles are the ways every app has. Games is left out while none is kept and New while the panel is that itself.
func Tiles[O any](v gamedesk.FrontView[O], fresh, games, players, looks, how Tile) (out []Tile) {
	as := func(t Tile, name string, act gamedesk.Act) Tile {
		if t.Name == "" {
			t.Name = name
		}
		t.Act = act
		return t
	}
	if v.Open != nil {
		out = append(out, as(fresh, "New game", gamedesk.GoNew))
	}
	if v.Games != "" {
		games.Under = v.Games
		out = append(out, as(games, "Games", gamedesk.GoGames))
	}
	players.Under = v.Players
	return append(out, as(players, "Players", gamedesk.GoPlayers), as(looks, "Equipment", gamedesk.GoLooks), as(how, "How to play", gamedesk.GoHow))
}

// FrontTitle is the first line of the front page's panel.
func FrontTitle(g *Page, r image.Rectangle, title string) {
	g.Say(title, (r.Min.X+r.Max.X)/2, r.Min.Y+74, r.Dx(), 58, canvas.SerifBold, canvas.Middle)
}

// Panel fills the front page's panel: a title, room for a picture and lines, the first of them in bold.
func Panel(g *Page, r image.Rectangle, title string, picture func(image.Rectangle), lines ...[]ink.Words) {
	const (
		in, down, tall, wide    = 40, 104, 880, 900
		px, first, small        = 38, 44, 34
		from, step              = 1054, 56
		beside, top, line, over = 980, 230, 54, 14
		most                    = 3
	)
	FrontTitle(g, r, title)
	if g.Wide {
		picture(rect(r.Min.X+in, r.Min.Y+down, r.Dx()-2*in, tall))
	} else {
		picture(rect(r.Min.X+in, r.Min.Y+down, wide, r.Dy()-down-in))
	}
	y := r.Min.Y + Pick(g.Wide, from, top)
	for i, l := range lines {
		size, st := px, canvas.Sans
		if i == 0 {
			size, st = first, canvas.SansBold
		}
		if g.Wide {
			g.Names(l, (r.Min.X+r.Max.X)/2, y, r.Dx()-in, size, small, st, theme.Black, canvas.Middle)
			y += step
			continue
		}
		x, room := r.Min.X+beside, r.Dx()-beside-in+in/4
		if s, all := typed(l); all {
			y = g.Tell(s, x, y, room, size, line, most, st, canvas.Start) + over
			continue
		}
		g.Names(l, x, y, room, size, small, st, theme.Black, canvas.Start)
		y += line + over
	}
}

// typed is a line none of which was written by hand.
func typed(of []ink.Words) (s string, all bool) {
	for _, w := range of {
		if len(w.Strokes) > 0 {
			return "", false
		}
		s += w.Typed
	}
	return s, true
}

// InRow puts n squares side by side in the middle of r, each as large as they go.
func InRow(r image.Rectangle, n int, each func(i int, at image.Rectangle)) {
	const apart = 16
	k := min(r.Dy(), (r.Dx()-apart*(n-1))/n)
	left := r.Min.X + (r.Dx()-n*k-apart*(n-1))/2
	for i := range n {
		each(i, rect(left+i*(k+apart), r.Min.Y+(r.Dy()-k)/2, k, k))
	}
}

// PlayersMark is a picture of two people, each with a piece an app draws.
func PlayersMark(g *Page, r image.Rectangle, piece func(i int, at image.Rectangle)) {
	k := float64(min(r.Dy(), 200))
	y := float64(r.Min.Y+r.Max.Y) / 2
	for i := range 2 {
		m := float64(r.Min.X+r.Max.X)/2 + float64(i*2-1)*k*.62
		g.Ring(m, y-k*.2, k*.19, 7, theme.Black)
		body := func(by float64) [][2]float64 { return half(m, y+k*.45, k*.42-by) }
		g.Polygon(body(0), theme.Black)
		g.Polygon(body(7), theme.White)
		g.Fill(image.Rect(int(m-k*.42), int(y+k*.45)-7, int(m+k*.42), int(y+k*.45)), theme.Black)
		c := int(k * .34)
		piece(i, rect(int(m)-c/2, int(y+k*.1), c, c))
	}
}

// half is the upper half of a circle.
func half(x, y, r float64) (out [][2]float64) {
	const steps = 24
	for i := range steps + 1 {
		a := math.Pi * float64(i) / steps
		out = append(out, [2]float64{x - r*math.Cos(a), y - r*math.Sin(a)})
	}
	return out
}
