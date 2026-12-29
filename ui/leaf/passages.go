package leaf

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Sizes several of the blocks have.
const (
	headPx  = 38 // of a bar
	namedPx = 36 // of a heading within a column
	notePx  = 32
	noteBy  = 41
	underBy = 42 // from one line of a name to the next
	rise    = .92
)

// bar is a heading, white on black.
type bar struct {
	plain
	leaves.Bar
}

const barTall = 58

func (b bar) high(float64, int) float64     { return barTall }
func (b bar) most(w float64, z int) float64 { return b.high(w, z) }
func (b bar) draw(x, y, w, _ float64, _ int) {
	const deep, inside, down, rightDown, rightPx, apart = 54, 16, 40, 39, 34, 30
	b.s.Fill(rectOf(x, y, w, deep), theme.Black)
	room := w - inside - inside
	if b.Right != "" {
		b.s.say(b.Right, x+w-inside, y+rightDown, room, rightPx, leaves.Plain, leaves.End, theme.White)
		room -= b.s.width(b.Right, rightPx, leaves.Plain) + apart
	}
	title, px := b.Title, headPx
	if b.Cut {
		title, px = b.s.short(title, room, px, leaves.Bold)
	}
	b.s.fit(title, x+inside, y+down, room, px, atlas.LeastPx, leaves.Bold, leaves.Start, theme.White)
}

// said is sentences run together, the first n of them.
type said struct {
	plain
	leaves.Say
	n int
}

func newSaid(s *setter, b leaves.Say) *said {
	n := len(b.Words)
	if b.Most > 0 {
		n = min(n, b.Most)
	}
	return &said{plain{s}, b, n}
}

// loose says that a sentence may be left out; long how many letters are said.
func (b *said) loose() bool { return !b.Whole && b.n > 1 }
func (b *said) long() int   { return len(strings.Join(b.Words[:b.n], " ")) }

const saidBy = 1.3

func (b *said) rows(w float64, z int) []string {
	return b.s.broken(strings.Join(b.Words[:b.n], " "), z+b.Plus, w, b.Looks)
}

func (b *said) high(w float64, z int) float64 {
	const under = 4
	return float64(len(b.rows(w, z))*step(z+b.Plus, saidBy) + under)
}

func (b *said) most(w float64, z int) float64 { return b.high(w, z) }

func (b *said) draw(x, y, w, _ float64, z int) {
	a, px := leaves.Start, z+b.Plus
	if b.Middle {
		a, x = leaves.Middle, x+w/2
	}
	b.s.lines(b.rows(w, z), x, y+float64(px)*rise, w, px, step(px, saidBy), b.Looks, a)
}

// note is a small slanted passage.
type note struct {
	plain
	leaves.Note
}

func (b note) high(w float64, _ int) float64 {
	return float64(len(b.s.broken(b.Words, notePx, w, leaves.Slanted))*noteBy + spare)
}
func (b note) most(w float64, z int) float64 { return b.high(w, z) }
func (b note) draw(x, y, w, _ float64, _ int) {
	b.s.lines(b.s.broken(b.Words, notePx, w, leaves.Slanted), x, y+30, w, notePx, noteBy, leaves.Slanted, leaves.Start)
}

// name is what the page is about, with a line under it.
type name struct {
	plain
	leaves.Name
}

const (
	nameMost, nameLeast, nameRows = 60, 42, 3
	nameBy                        = 1.2
	nameUnderPx, nameUnderBy      = 38, 48
	nameHand, nameHandMost        = 84, 3.2 // how high one by hand stands and its most pixels to a unit
	nameHandAir                   = 16      // under one by hand
)

func (b name) rows(w float64) (px int, rows, under []string) {
	most := b.Px
	if most == 0 {
		most = nameMost
	}
	px, rows = b.s.fitted(b.Name.Name, most, w, nameLeast, nameRows, leaves.Titled)
	if b.Under != "" {
		under = b.s.broken(b.Under, nameUnderPx, w, leaves.Slanted)
	}
	return px, rows, under
}

func (b name) high(w float64, _ int) float64 {
	const air = 6
	px, rows, under := b.rows(w)
	return b.over(px, rows) + float64(nameUnderBy*len(under)) + air
}
func (b name) most(w float64, z int) float64 { return b.high(w, z) }
func (b name) draw(x, y, w, _ float64, _ int) {
	px, rows, under := b.rows(w)
	if len(b.Hand) > 0 {
		b.s.hand(b.Hand, x, y, w, nameHand, nameHandMost, false)
	} else {
		b.s.lines(rows, x, y+.9*float64(px), w, px, step(px, nameBy), leaves.Titled, leaves.Start)
	}
	b.s.lines(under, x, y+b.over(px, rows)+34, w, nameUnderPx, nameUnderBy, leaves.Slanted, leaves.Start)
}

// over is how high the name stands over what is under it.
func (b name) over(px int, rows []string) float64 {
	if len(b.Hand) > 0 {
		return nameHand + nameHandAir
	}
	return float64(px*len(rows)) * nameBy
}

// facts are labels with their values; what is long goes on under itself, the value first, then the label.
type facts struct {
	plain
	leaves.Facts
}

const (
	factBy, factAir, factMore = 1.28, 18, 14
	factApart, factLeast      = 26, .42 // from a label to its value; the least share of the width that has
)

// fact is a row set out: the rows of its label, those of its value and the room the value leaves the label.
type fact struct {
	label, value []string
	room         float64
}

func (f fact) rows() int { return max(len(f.label), len(f.value)) }

func (b facts) set(w float64, z int) (out []fact) {
	for _, r := range b.Rows {
		value := b.s.broken(r[1], z, max(w-b.s.width(r[0], z, leaves.Plain)-factApart, w*factLeast), leaves.Bold)
		room := w - factApart
		for _, v := range value {
			room = min(room, w-factApart-b.s.width(v, z, leaves.Bold))
		}
		out = append(out, fact{b.s.broken(r[0], z, room, leaves.Plain), value, room})
	}
	return out
}

func (b facts) high(w float64, z int) (sum float64) {
	for _, f := range b.set(w, z) {
		sum += float64(step(z, factBy)*f.rows() + factAir)
	}
	return sum
}
func (b facts) most(w float64, z int) float64 { return b.high(w, z) + factMore*float64(len(b.Rows)) }
func (b facts) draw(x, y, w, h float64, z int) {
	const first, ruleUp = .98, 5
	more := (h - b.high(w, z)) / float64(len(b.Rows))
	for _, f := range b.set(w, z) {
		at := y + first*float64(z) + more/2
		b.s.lines(f.label, x, at, f.room, z, step(z, factBy), leaves.Plain, leaves.Start)
		b.s.lines(f.value, x+w, at, w, z, step(z, factBy), leaves.Bold, leaves.End)
		y += float64(step(z, factBy)*f.rows()+factAir) + more
		b.s.rule(x, y-ruleUp, w)
	}
}

// bigBy is from one line of a long label beside a result to the next.
const bigBy = 38

// big is a result in a box of its own.
type big struct {
	plain
	leaves.Big
}

func (b big) high(float64, int) float64 {
	const usual = 108
	if b.Deep == 0 {
		return usual
	}
	return float64(b.Deep)
}
func (b big) most(w float64, z int) float64 { return b.high(w, z) }
func (b big) draw(x, y, w, h float64, _ int) {
	const inside, labelPx, valuePx, edge, apart = 26, 40, 60, 5, 24
	fill := theme.Yellow
	if b.Fill != "" {
		fill = theme.Named(b.Fill)
	}
	r := rectOf(x, y, w, h)
	b.s.Fill(r, fill)
	b.s.Outline(r, edge, theme.Black)
	room := w - inside - inside
	label := max(room/2, room-apart-b.s.width(b.Value, valuePx, leaves.Bold))
	if rows := b.s.broken(b.Label, atlas.LeastPx, label, leaves.Plain); len(rows) > 1 { // it goes on under itself
		top := y + h/2 + 15 - bigBy*float64(len(rows)-1)/2
		for i, words := range rows {
			b.s.fit(words, x+inside, top+bigBy*float64(i), label, atlas.LeastPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.On(fill))
		}
	} else {
		b.s.fit(b.Label, x+inside, y+h/2+15, label, labelPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.On(fill))
	}
	b.s.fit(b.Value, x+w-inside, y+h/2+21, max(room/2-apart, room-apart-b.s.width(b.Label, labelPx, leaves.Plain)), valuePx, atlas.LeastPx, leaves.Bold, leaves.End, theme.On(fill))
}

// told are headings, each with what stands under it.
type told struct {
	plain
	leaves.Told
}

const (
	toldBy            = 1.27
	toldHead, toldAir = 46, 12
)

func (b told) high(w float64, z int) (sum float64) {
	for _, p := range b.Parts {
		sum += float64(toldHead + len(b.s.broken(p[1], z, w, leaves.Plain))*step(z, toldBy) + toldAir)
	}
	return sum
}
func (b told) most(w float64, z int) float64 { return b.high(w, z) }
func (b told) draw(x, y, w, _ float64, z int) {
	for _, p := range b.Parts {
		b.s.say(p[0], x, y+34, w, namedPx, leaves.Bold, leaves.Start, theme.Black)
		y += toldHead
		rows := b.s.broken(p[1], z, w, leaves.Plain)
		b.s.lines(rows, x, y+rise*float64(z), w, z, step(z, toldBy), leaves.Plain, leaves.Start)
		y += float64(len(rows)*step(z, toldBy) + toldAir)
	}
}

// steps are numbered sentences; a heading among them stands bold without a number.
type steps struct {
	plain
	leaves.Steps
}

const (
	stepIn, stepAir = 62, 12
	stepBy          = 1.24
)

// row is how one of them is laid out: a heading in bold from the edge on, a step in from it.
func (b steps) row(t string, w float64, z int) (rows []string, in float64, looks leaves.Looks) {
	if name, is := almanac.Heading(t); is {
		return b.s.broken(name, z, w, leaves.Bold), 0, leaves.Bold
	}
	return b.s.broken(t, z, w-stepIn, leaves.Plain), stepIn, leaves.Plain
}

func (b steps) high(w float64, z int) (sum float64) {
	for _, t := range b.Steps.Steps {
		rows, _, _ := b.row(t, w, z)
		sum += float64(len(rows)*step(z, stepBy) + stepAir)
	}
	return sum
}
func (b steps) most(w float64, z int) float64 { return b.high(w, z) }
func (b steps) draw(x, y, w, _ float64, z int) {
	const first = .95
	number := max(b.First, 1)
	for _, t := range b.Steps.Steps {
		at := y + first*float64(z)
		rows, in, looks := b.row(t, w, z)
		if in > 0 {
			b.s.say(strconv.Itoa(number), x, at, stepIn, z, leaves.Bold, leaves.Start, theme.Black)
			number++
		}
		b.s.lines(rows, x+in, at, w-in, z, step(z, stepBy), looks, leaves.Start)
		y += float64(len(rows)*step(z, stepBy) + stepAir)
	}
}

// warn is a warning in a red frame.
type warn struct {
	plain
	leaves.Warn
}

const (
	warnIn, warnEdge = 24, 8
	warnHead         = 54
)

func (b warn) high(w float64, z int) float64 {
	room := w - warnIn - warnIn
	sum := warnHead + warnIn + warnIn + len(b.s.broken(b.Words, z, room, leaves.Plain))*step(z, saidBy)
	if b.Whose != "" {
		sum += len(b.s.broken(b.Whose, notePx, room, leaves.Slanted)) * noteBy
	}
	return float64(sum)
}
func (b warn) most(w float64, z int) float64 { return b.high(w, z) }
func (b warn) draw(x, y, w, h float64, z int) {
	b.s.Outline(rectOf(x, y, w, h), warnEdge, theme.Red)
	screens.Boxed(b.s.Canvas, rectOf(x+warnEdge, y+warnEdge, w-warnEdge-warnEdge, h-warnEdge-warnEdge), spare)
	x, room := x+warnIn, w-warnIn-warnIn
	b.s.fit(b.Title, x, y+warnIn+34, room, mostPx, namedPx, leaves.Bold, leaves.Start, theme.Black)
	y += warnIn + warnHead
	y = b.s.lines(b.s.broken(b.Words, z, room, leaves.Plain), x, y+rise*float64(z), room, z, step(z, saidBy), leaves.Plain, leaves.Start)
	if b.Whose != "" {
		b.s.lines(b.s.broken(b.Whose, notePx, room, leaves.Slanted), x, y, room, notePx, noteBy, leaves.Slanted, leaves.Start)
	}
}
