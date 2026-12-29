package gameroom

import (
	"fmt"
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"
)

// Sizes on the page of a new game. A row is a label with buttons under it.
const (
	RowDown, RowTall   = 56, 96 // from a row's top to its buttons with how tall those are
	RowStep            = 182    // from one row to the next
	WhoStep            = 350    // the same of a seat with the computer's levels under it
	labelDown, labelPx = 38, 38
	startW, startH     = 660, 100
	startPx, startUp   = 50, 126 // over the foot
)

// Label names a row.
func Label(g *Page, x, y, w int, s string) {
	g.Say(s, x, y+labelDown, w, labelPx, canvas.SansBold, canvas.Start)
}

// Choose is a row of choices, so tall and so large. Each asks for act, at counting them from first.
func Choose(g *Page, r image.Rectangle, name string, of []gamedesk.Choice, px int, act gamedesk.Act, first int) {
	Label(g, r.Min.X, r.Min.Y, r.Dx(), name)
	Pushes(g, image.Rect(r.Min.X, r.Min.Y+RowDown, r.Max.X, r.Max.Y+RowDown), of, px, act, first)
}

// Pushes are choices without a label.
func Pushes(g *Page, r image.Rectangle, of []gamedesk.Choice, px int, act gamedesk.Act, first int) {
	var out []gamepage.Choice
	for _, c := range of {
		out = append(out, gamepage.Choice(c))
	}
	g.Choices(r, out, px, act, first)
}

// Strength is said under the levels of the computer.
const Strength = "Strength is approximate."

// Who chooses who has a seat, with the piece of its side at the right. It answers how much of the page it took.
func Who(g *Page, at image.Point, w int, s gamedesk.SeatView, seat int, note string, piece func(image.Rectangle)) int {
	const counter, up, right, px, slim, levelDown, levelH, levelPx, noteDown = 70, 22, 76, 36, 34, 166, 124, 34, 326
	Label(g, at.X, at.Y, w-right, s.Side)
	piece(rect(at.X+w-right, at.Y-up, counter, counter))
	row := rect(at.X, at.Y+RowDown, w, RowTall)
	for i, c := range s.Who {
		g.Push(gamepage.Across(row, len(s.Who), i, 14), gamepage.Choice(c), Pick(len(s.Who) > 4, slim, px), canvas.Sans, s.Acts[i], seat)
	}
	if s.Levels == nil {
		return RowStep
	}
	Pushes(g, rect(at.X, at.Y+levelDown, w, levelH), s.Levels, levelPx, gamedesk.SeatLevel, seat*len(s.Levels))
	g.Say(note, at.X, at.Y+noteDown, w, gamepage.Label, canvas.Sans, canvas.Start)
	return WhoStep
}

// DialW is how wide a Dial is.
const DialW = dialUp + dialArrow

const dialUp, dialArrow = 256, 96

// Dial is a value with an arrow each way; act is asked for with 0 for less and 1 for more. before is said at its
// left.
func Dial(g *Page, x, y int, before string, d gamedesk.Dial, act gamedesk.Act) {
	const text, tall, px, valuePx, mid, room = 56, 92, 36, 40, 176, 156
	g.Say(before, x-18, y+text, 220, px, canvas.Sans, canvas.End)
	g.Step(rect(x, y, dialArrow, tall), -1, false, d.Down, act, 0)
	g.Fit(d.Value, x+mid, y+text+2, room, valuePx, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	g.Step(rect(x+dialUp, y, dialArrow, tall), 1, false, d.Up, act, 1)
}

// Tick is something to have or not, in a box to tick.
func Tick(g *Page, r image.Rectangle, says string, on bool, act gamedesk.Act, at int) {
	const box, in, down, px = 56, 4, 20, 36
	b := rect(r.Min.X+in, r.Min.Y+down, box, box)
	g.Panel(b, 0, 5, theme.White, theme.Black)
	if on {
		x, y := float64(b.Min.X), float64(b.Min.Y)
		g.Polyline([][2]float64{{x + 10, y + 28}, {x + 24, y + 42}, {x + 48, y + 10}}, 8, Same(theme.Black))
	}
	g.Fit(says, r.Min.X+80, r.Min.Y+62, r.Dx()-80, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
	g.Spot(r, act, at)
}

// Start is the button over the foot; Stands says there instead why there is none.
func Start(g *Page, label string, act gamedesk.Act) {
	g.Button(rect((g.W-startW)/2, g.H-gamepage.Foot-startUp, startW, startH), label, true, startPx, act, 0)
}

func Stands(g *Page, why string) {
	w := g.W - 2*gamepage.Margin
	at := g.H - gamepage.Foot - startUp
	g.Box(rect(gamepage.Margin, at-6, w, startH+6), 6)
	g.Fit(why, g.W/2, at+60, w-40, 40, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
}

// Cards are how the looks are drawn on the page that chooses between them: Picture is how tall the room for one is
// on a page on its side and Beside where the words begin upright.
type Cards struct{ Picture, Beside int }

// Look is one of them.
type Look struct{ Name, What string }

// Looks draws a card for each look, the one in use with a broad edge. draw draws in the room of a card.
func Looks(g *Page, of []Look, used int, c Cards, draw func(i int, card image.Rectangle)) {
	const top, apart, tall, step, on, off, words, under = 150, 20, 464, 480, 10, 3, 54, 124
	w := g.W - 2*gamepage.Margin
	for i, l := range of {
		r := rect(gamepage.Margin, top+i*step, w, tall)
		if g.Wide {
			r = gamepage.Across(rect(gamepage.Margin, top, w, c.Picture+under), len(of), i, apart)
		}
		g.Box(r, float64(Pick(i == used, on, off)))
		g.Spot(r, gamedesk.SetLook, i)
		name := l.Name
		if i == used {
			name += ", in use"
		}
		draw(i, r)
		if g.Wide {
			m := (r.Min.X + r.Max.X) / 2
			g.Fit(name, m, r.Min.Y+c.Picture, r.Dx()-20, 46, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
			g.Tell(l.What, m, r.Min.Y+c.Picture+words, r.Dx()-40, 34, 42, 2, canvas.Sans, canvas.Middle)
			continue
		}
		x := r.Min.X + c.Beside
		g.Fit(name, x, r.Min.Y+180, r.Max.X-x-40, 48, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
		g.Tell(l.What, x, r.Min.Y+246, r.Max.X-x-40, 38, 50, 3, canvas.Sans, canvas.Start)
	}
}

// Facing chooses whether the page turns to whoever moves. It answers where it ends.
func Facing(g *Page, y int, turning bool) int {
	w := g.W - 2*gamepage.Margin
	g.Say("Two people at one tablet", gamepage.Margin, y+40, w, 40, canvas.SansBold, canvas.Start)
	g.Choices(rect(gamepage.Margin, y+58, w, 120), []gamepage.Choice{
		{Name: ink.Words{Typed: "Page stays as it is"}, Under: "both sit on one side", On: !turning},
		{Name: ink.Words{Typed: "Turn the page to whoever moves"}, Under: "facing each other", On: turning},
	}, 38, gamedesk.SetTurning, 0)
	return y + 178
}

// Lesson is a page of how to play: what it says over and under its drawing. Wide is the drawing's width over its
// height, 0 for a square.
type Lesson struct {
	Title, Says, Under string
	Wide               float64
	Draw               func(g *Page, r image.Rectangle)
}

// Lesson draws page at of so many.
func (p *Painter) Lesson(g *Page, l Lesson, at, pages int) {
	const (
		titlePx, titleLeast, px, step, underPx, underStep = 56, 40, 40, 50, 36, 46
		top, tall, broad, beside, low, most               = 150, 1290, 1330, 60, 1330, 12
		room, end, down, inset                            = Upright, 1800, 60, 220
	)
	p.LessonHead(g, at, pages)
	shape := l.Wide
	if shape == 0 {
		shape = 1
	}
	if g.Wide {
		w := min(tall*shape, broad)
		h := w / shape
		l.Draw(g, rect(gamepage.Margin, top+int(tall-h)/2, int(w), int(h)))
		x := gamepage.Margin + int(w) + beside
		room := g.W - gamepage.Margin - x
		g.Fit(l.Title, x, 220, room, titlePx, titleLeast, canvas.SerifBold, theme.Black, canvas.Start)
		y := g.Tell(l.Says, x, 300, room, px, step, most, canvas.Sans, canvas.Start)
		if y = g.Tell(l.Under, x, y+26, room, underPx, underStep, most, canvas.Sans, canvas.Start); y > low {
			g.Cut = append(g.Cut, l.Title)
		}
		Arrows(g, x, 1340, room, at, pages)
		return
	}
	g.Say(l.Title, gamepage.Margin, 220, room, titlePx, canvas.SerifBold, canvas.Start)
	y := g.Tell(l.Says, gamepage.Margin, 292, room, px, step, most, canvas.Sans, canvas.Start) - 14
	w := min(room, float64(end-14-y)*shape)
	h := int(w / shape)
	l.Draw(g, rect(gamepage.Margin+(room-int(w))/2, y, int(w), h))
	if g.Tell(l.Under, gamepage.Margin+inset, y+h+down, room-2*inset, underPx, underStep, most, canvas.Sans, canvas.Start) > g.H-gamepage.Foot {
		g.Cut = append(g.Cut, l.Title)
	}
	Arrows(g, gamepage.Margin, 1890, room, at, pages)
}

// LessonHead titles a page of how to play and gives it its way home.
func (p *Painter) LessonHead(g *Page, at, pages int) {
	g.Titled("How to play", fmt.Sprintf("Page %d of %d", at+1, pages), p.Mark)
	g.Along(p.Along(gamedesk.GoHome)...)
}

// Arrows go through the pages of how to play, one at each end of a room.
func Arrows(g *Page, x, y, room, at, pages int) {
	const w, h = 200, 100
	g.Step(rect(x, y, w, h), -1, false, at > 0, gamedesk.Turn, at-1)
	g.Step(rect(x+room-w, y, w, h), 1, false, at < pages-1, gamedesk.Turn, at+1)
}
