package leaf

import (
	"image"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

func number(n int) string { return strconv.Itoa(n) }

// choices are buttons of which any may be chosen: one that is stands white on black with a tick.
type choices struct {
	plain
	leaves.Choices
}

const (
	choiceApart, choiceHead = 12, 52
	choicePx, choiceTicked  = 38, 56
)

func (b choices) down() int { return (len(b.Of) + b.Across - 1) / b.Across }

func (b choices) tall(row float64) float64 {
	out := row*float64(b.down()) + float64(choiceApart*(b.down()-1))
	if b.Title != "" {
		out += choiceHead
	}
	return out
}

func (b choices) high(float64, int) float64 {
	low, _ := limits(b.Low, b.Choices.Most, 74, 104)
	return b.tall(low)
}
func (b choices) most(float64, int) float64 {
	_, most := limits(b.Low, b.Choices.Most, 74, 104)
	return b.tall(most)
}

func (b choices) draw(x, y, w, h float64, _ int) {
	const inside, tickIn, tickBy = 24, 36, .9
	if b.Title != "" {
		b.s.fit(b.Title, x, y+36, w, choicePx, atlas.LeastPx, leaves.Bold, leaves.Start, theme.Black)
		y, h = y+choiceHead, h-choiceHead
	}
	if b.Family != "" {
		b.s.fit(b.Family, x, y+h/2+baselineDown, float64(b.First-choiceApart), penLabelPx, atlas.LeastPx, leaves.Bold, leaves.Start, theme.Black)
		x, w = x+float64(b.First), w-float64(b.First)
	}
	each := (w - float64(choiceApart*(b.Across-1))) / float64(b.Across)
	deep := (h - float64(choiceApart*(b.down()-1))) / float64(b.down())
	for i, of := range b.Of {
		left, top := x+(each+choiceApart)*float64(i%b.Across), y+(deep+choiceApart)*float64(i/b.Across)
		r, mid, room, ink := rectOf(left, top, each, deep), left+each/2, each-inside, theme.Black
		if of.On {
			b.s.Fill(r, theme.Black)
			b.s.ticks(left+tickIn, top+deep/2, tickBy, theme.White)
			mid, room, ink = mid+choiceTicked/2, room-choiceTicked, theme.White
		} else {
			b.s.Outline(r, screens.ButtonEdge, theme.Black)
		}
		label := of.Label
		if b.Cut {
			label, _ = b.s.short(label, room, choicePx, leaves.Bold)
		}
		b.s.fit(label, mid, top+deep/2+baselineDown, room, choicePx, atlas.LeastPx, leaves.Bold, leaves.Middle, ink)
		b.s.does(r, of.Act)
	}
}

// board is the board of keys; what each does is asked of the page.
type board struct {
	plain
	leaves.Keys
}

func (board) high(float64, int) float64       { return float64(keys.Tall(keys.Writing)) }
func (b board) most(w float64, z int) float64 { return b.high(w, z) }
func (b board) draw(x, y, w, _ float64, _ int) {
	b.s.pressed(keys.Board(image.Pt(whole(x), whole(y)), whole(w), keys.Writing), b.Types, b.Deletes)
}

// pressed draws keys, each of which does what types says of what it enters.
func (s *setter) pressed(of []keys.Key, types func(string) leaves.Act, deletes leaves.Act) {
	keys.Draw(s.Canvas, of)
	for _, k := range of {
		switch k.Does {
		case keys.Delete:
			s.does(k.Box, deletes)
		case keys.Space:
			s.does(k.Box, types(" "))
		default:
			s.does(k.Box, types(k.Types))
		}
	}
}

// pad is the board of figures.
type pad struct {
	plain
	leaves.Pad
}

func (pad) high(float64, int) float64 { return 520 }
func (pad) most(float64, int) float64 { return 640 }
func (b pad) draw(x, y, w, h float64, _ int) {
	b.s.pressed(keys.Figures(rectOf(x, y, w, h), b.Signed), b.Types, b.Deletes)
}

// typed is what the keys entered; only the one they enter into has a cursor.
type typed struct {
	plain
	leaves.Typed
}

func (typed) high(float64, int) float64       { return 130 }
func (b typed) most(w float64, z int) float64 { return b.high(w, z) }
func (b typed) draw(x, y, w, h float64, _ int) {
	const px, least, edge, inside, cursor = 52, 30, 7, 28, 24
	r, words, z := rectOf(x, y, w, h), b.Words, px
	room := w - inside - inside - cursor
	for z > least && b.s.width(words, z, leaves.Bold) > room {
		z--
	}
	if !b.On {
		screens.Boxed(b.s.Canvas, r, screens.ButtonEdge)
		b.s.say(words, x+inside, y+h/2+float64(screens.LabelDrop(z)), room, z, leaves.Bold, leaves.Start, theme.Black)
		b.s.does(r, b.Act)
		return
	}
	// The last of what was typed is what the reader looks at.
	for of := []rune(words); b.s.width(words, z, leaves.Bold) > room; words = string(of) {
		of = of[1:]
	}
	keys.Typed(b.s.Canvas, r, words, z)
	b.s.Outline(r, edge, theme.Black)
	b.s.does(r, b.Act)
}
