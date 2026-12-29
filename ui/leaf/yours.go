package leaf

import (
	"image/color"
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// What the rows of the reader's own pages share.
const (
	missedPx       = 34 // of what nobody wrote down
	handMost       = .75
	rowRule        = 2
	starR, starBy  = 17, 42
	baselineDown   = 13
	missedBaseline = 12
)

// limits are the least and the most height of a row, each the usual one where it is not given.
func limits(low, most, usualLow, usualMost int) (float64, float64) {
	if low == 0 {
		low = usualLow
	}
	if most == 0 {
		most = usualMost
	}
	return float64(low), float64(max(low, most))
}

// asked is lines that a tap changes.
type asked struct {
	plain
	leaves.Lines
}

func (b asked) sizes() (low, most float64) { return limits(b.Low, b.Most, 66, 106) }

func (b asked) head() float64 {
	if b.Title == "" {
		return 0
	}
	return barTall
}
func (b asked) high(float64, int) float64 {
	low, _ := b.sizes()
	return b.head() + low*float64(len(b.Rows))
}
func (b asked) most(float64, int) float64 {
	_, most := b.sizes()
	return b.head() + most*float64(len(b.Rows))
}

func (b asked) draw(x, y, w, h float64, z int) {
	const inside, labelPx, valuePx, missed, end, apart = 8, 38, 40, 36, 52, 30
	if b.Title != "" {
		bar{b.plain, leaves.Bar{Title: b.Title}}.draw(x, y, w, barTall, z)
	}
	step := (h - b.head()) / float64(len(b.Rows))
	y += b.head()
	for _, r := range b.Rows {
		value, px, looks := r.Value, valuePx, leaves.Bold
		if value == "" {
			value, px, looks = leaves.NotWritten, missed, leaves.Slanted
		}
		mid, room := y+step/2+baselineDown, w-end-inside-apart
		label := math.Min(b.s.width(r.Label, labelPx, leaves.Plain), room/2)
		value, px = b.s.short(value, room-label, px, looks)
		b.s.shorter(r.Label, x+inside, mid, math.Max(label, room-b.s.width(value, px, looks)), labelPx, leaves.Plain)
		b.s.say(value, x+w-end, mid, room, px, looks, leaves.End, theme.Black)
		if r.Act.Does() {
			b.s.opens(x+w-arrowReach-arrowReach, y+step/2)
			b.s.does(rectOf(x, y, w, step), r.Act)
		}
		y += step
		b.s.rule(x, y, w)
	}
}

// rating is a button for each rating and one for none.
type rating struct {
	plain
	leaves.Rating
}

func (rating) high(float64, int) float64       { return 88 }
func (b rating) most(w float64, z int) float64 { return b.high(w, z) }
func (b rating) draw(x, y, w, _ float64, _ int) {
	const tall, step, wide, labelDown = 80, 92, 166, 56
	left := x + w - float64(step*b.Most) - wide
	b.s.fit(b.Label, x, y+labelDown, left-x-rowRule, penLabelPx, atlas.LeastPx, leaves.Bold, leaves.Start, theme.Black)
	for i := range b.Most {
		n := i + 1
		b.s.button(rectOf(left+float64(step*i), y, tall, tall), leaves.Button{Label: number(n), Act: b.Give(n), On: n == b.Given})
	}
	b.s.button(rectOf(x+w-wide, y, wide, tall), leaves.Button{Label: "None", Act: b.Give(leaves.NoRating), On: b.Given == leaves.NoRating})
}

// rated draws a rating as marks, the first about x and y.
func (s *setter) rated(x, y float64, given, most int) {
	for _, m := range leaves.Rated(starR, 0, starR, starBy, given, most) {
		s.mark(m, x, y)
	}
}

// words draws what was typed or written by hand on a line whose baseline is y.
func (s *setter) words(of ink.Words, x, y, w float64, px int, looks leaves.Looks) {
	const over, under = 50, 14 // the room ink has about the baseline
	if len(of.Strokes) > 0 {
		s.hand(of.Strokes, x, y-over, w, over+under, handMost, false)
		return
	}
	s.shorter(of.Typed, x, y, w, px, looks)
}

// shorter is fit for words of the reader's, which may be of any length: what does not go on the line is
// left out behind three points.
func (s *setter) shorter(words string, x, y, w float64, px int, looks leaves.Looks) {
	words, px = s.short(words, w, px, looks)
	s.say(words, x, y, w, px, looks, leaves.Start, theme.Black)
}

// short is some words with their size as they go on a line so wide.
func (s *setter) short(words string, w float64, px int, looks leaves.Looks) (string, int) {
	const more = "..."
	for px > atlas.LeastPx && s.width(words, px, looks) > w {
		px--
	}
	if s.width(words, px, looks) > w {
		of := []rune(words)
		for len(of) > 0 && s.width(string(of)+more, px, looks) > w {
			of = of[:len(of)-1]
		}
		words = string(of) + more
	}
	return words, px
}

// entries are what the reader wrote down.
type entries struct {
	plain
	leaves.Entries
}

func (b entries) high(float64, int) float64 {
	low, _ := limits(b.Low, b.Most, 96, 176)
	return low * float64(len(b.Rows))
}
func (b entries) most(float64, int) float64 {
	_, most := limits(b.Low, b.Most, 96, 176)
	return most * float64(len(b.Rows))
}

func (b entries) draw(x, y, w, h float64, _ int) {
	const (
		named, stars, says, apart = .4, .43, 240, 16 // shares of the width; from the rating to what is said
		namePx, underPx, underBy  = 42, 34, 46
		tick, tickEdge, ticked    = 48, 5, 70
		end, inside               = 44, 4
	)
	step, left := h/float64(len(b.Rows)), 0.0
	if b.Boxes {
		left = ticked
	}
	for _, r := range b.Rows {
		mid := y + step/2
		if b.Boxes {
			b.s.box(x+inside, mid-tick/2, tick, tick, leaves.Fill{Hue: leaves.White}, tickEdge)
			if r.On {
				b.s.ticks(x+inside+tick/2, mid, 1, theme.Black)
			}
		}
		room := w*named - left
		if r.Most == 0 && r.Says.Empty() { // all of it up to what is at its end
			room = w - left - end - apart - apart - b.s.width(r.End, namePx, leaves.Bold)
		}
		b.s.words(r.Name, x+left, mid-inside, room, namePx, leaves.Bold)
		b.s.fit(r.Under, x+left, mid-inside+underBy, room, underPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
		if r.Most > 0 {
			if r.Rating == leaves.NoRating {
				b.s.say("no rating", x+w*stars, mid+missedBaseline, w, missedPx, leaves.Slanted, leaves.Start, theme.Black)
			} else {
				b.s.rated(x+w*stars, mid, r.Rating, r.Most)
			}
		}
		b.s.words(r.Says, x+w*stars+says, mid+baselineDown, w*(1-stars)-says-end-apart, underPx, leaves.Plain)
		b.s.fit(r.End, x+w-end-apart, mid+baselineDown, w*(1-named)-end-apart, namePx, atlas.LeastPx, leaves.Bold, leaves.End, theme.Black)
		if !b.Boxes {
			b.s.opens(x+w-arrowReach-arrowReach, mid)
		}
		b.s.does(rectOf(x, y, w, step), r.Act)
		y += step
		b.s.rule(x, y, w)
	}
}

// side is things side by side.
type side struct {
	plain
	leaves.Side
}

const sideHead = 66

func (b side) high(float64, int) float64 {
	low, _ := limits(b.Low, b.Most, 58, 92)
	return sideHead + low*float64(len(b.Rows))
}
func (b side) most(float64, int) float64 {
	_, most := limits(b.Low, b.Most, 58, 92)
	return sideHead + most*float64(len(b.Rows))
}

func (b side) draw(x, y, w, h float64, _ int) {
	const (
		least, px, headPx            = .25, 36, 40
		inside, after, apart, labels = 14, 24, 24, 4
		headDown, under, line        = 44, 62, 5
	)
	first := w * least
	for _, r := range b.Rows {
		first = math.Max(first, b.s.width(r.Label, px, leaves.Plain)+after)
	}
	each := (w - first) / float64(len(b.Heads))
	for i, t := range b.Heads {
		b.s.words(t, x+first+each*float64(i)+inside, y+headDown, each-apart, headPx, leaves.Bold)
	}
	b.s.Fill(rectOf(x, y+under, w, line), theme.Black)
	step, at := (h-sideHead)/float64(len(b.Rows)), y+sideHead
	for _, r := range b.Rows {
		mid := at + step/2
		b.s.fit(r.Label, x+labels, mid+baselineDown, first-inside, px, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
		for i, c := range r.Cells {
			left := x + first + each*float64(i) + inside
			switch {
			case c.Rating != leaves.NoRating:
				b.s.rated(left, mid, c.Rating, c.Most)
			case c.Has():
				b.s.words(c.Words, left, mid+baselineDown, each-apart, px, leaves.Bold)
			default:
				b.s.fit(leaves.NotWritten, left, mid+missedBaseline, each-apart, missedPx, atlas.LeastPx, leaves.Slanted, leaves.Start, theme.Black)
			}
		}
		at += step
		b.s.rule(x, at, w)
	}
	for i := range b.Heads {
		b.s.Fill(rectOf(x+first+each*float64(i), y, rowRule, at-y), theme.Line)
	}
}

// ticks draws a tick about a place, so many times its usual size.
func (s *setter) ticks(x, y, by float64, hue color.Color) {
	const wide = 8
	screens.Strokes(s.Canvas, hue, wide*by, [][2]float64{{x - 16*by, y}, {x - 4*by, y + 14*by}, {x + 18*by, y - 16*by}})
}
