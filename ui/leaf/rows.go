package leaf

import (
	"math"
	"slices"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// see is ways to other pages, as many on a line as go there.
type see struct {
	plain
	leaves.See
}

const (
	seePx, seeTall, seeIn = 36, 74, 88 // seeIn is what a button has beside its words
	seeApart, seeDown     = 14, 12
	seeHead               = 48
	arrowBack, arrowReach = 38, 16 // of the sign that something opens
)

type wayPut struct {
	leaves.Button
	wide float64
}

func (b see) lines(w float64) [][]wayPut {
	rows, free := [][]wayPut{nil}, w
	for _, way := range b.Ways {
		need := math.Min(w, b.s.width(way.Label, seePx, leaves.Plain)+seeIn)
		if last := len(rows) - 1; len(rows[last]) > 0 && need > free {
			rows, free = append(rows, nil), w
		}
		last := len(rows) - 1
		rows[last] = append(rows[last], wayPut{way, need})
		free -= need + seeApart
	}
	return rows
}

func (b see) high(w float64, _ int) float64 {
	sum := len(b.lines(w))*(seeTall+seeDown) - seeDown + spare
	if b.Title != "" {
		sum += seeHead
	}
	return float64(sum)
}
func (b see) most(w float64, z int) float64 { return b.high(w, z) }
func (b see) draw(x, y, w, _ float64, _ int) {
	if b.Title != "" {
		b.s.say(b.Title, x, y+34, w, namedPx, leaves.Bold, leaves.Start, theme.Black)
		y += seeHead
	}
	for _, row := range b.lines(w) {
		spare, at := w+seeApart, x
		for _, p := range row {
			spare -= p.wide + seeApart
		}
		for _, p := range row {
			wide := p.wide + spare/float64(len(row))
			b.way(p.Button, at, y, wide)
			at += wide + seeApart
		}
		y += seeTall + seeDown
	}
}

// way is a button that opens another page: outlined, with an arrow; one that is chosen is white on black.
func (b see) way(of leaves.Button, x, y, w float64) {
	const inside, edge = 20, 3
	r, ink := rectOf(x, y, w, seeTall), theme.Black
	if of.On {
		b.s.Fill(r, theme.Black)
		ink = theme.White
	}
	b.s.Outline(r, edge, theme.Black)
	b.s.fit(of.Label, x+inside, y+seeTall/2+13, w-seeIn+12, seePx, atlas.LeastPx, leaves.Plain, leaves.Start, ink)
	if !of.On {
		b.s.opens(x+w-arrowBack, y+seeTall/2)
	}
	b.s.does(r, of.Act)
}

// opens is the sign of what a tap opens: an arrowhead from x, about the height y.
func (s *setter) opens(x, y float64) {
	const reach, wide = 14, 5
	screens.Strokes(s.Canvas, theme.Black, wide, [][2]float64{{x, y - reach}, {x + arrowReach, y}, {x, y + reach}})
}

// items are rows a tap opens, down as many columns as stand side by side.
type items struct {
	plain
	leaves.Items
}

const (
	itemPx, itemLeast   = 38, 32
	itemUnderPx         = 34
	itemLow, itemMost   = 84, 130
	itemUnder, itemAir  = 38, 18
	itemOpens, itemNext = 44, 40 // the room of the arrow; between two columns
	pictureWide         = 190
	itemLines           = 2
)

// itemPut is a row as it is measured.
type itemPut struct {
	leaves.Item
	px         int
	rows       []string
	room, end  float64
	tall, deep float64 // the least height of the row; that of its words
}

func (b items) across() int { return max(1, b.Across) }

// down is how many rows a column has.
func (b items) down() int { return max(1, (len(b.Rows)+b.across()-1)/b.across()) }

func (b items) each(w float64) float64 {
	return (w - itemNext*float64(b.across()-1)) / float64(b.across())
}

func (b items) put(w float64) (out []itemPut) {
	low := float64(itemLow)
	if b.Low > 0 {
		low = float64(b.Low)
	}
	for _, r := range b.Rows {
		p := itemPut{Item: r, room: w - float64(b.First)}
		if r.Act.Does() {
			p.end = itemOpens
		}
		if r.Picture.Has() {
			p.end += pictureWide
		}
		p.room -= p.end
		if r.End != "" {
			p.room -= b.s.width(r.End, namedPx, leaves.Bold) + seeApart
		}
		p.px, p.rows = b.s.fitted(r.Name, itemPx, p.room, itemLeast, max(itemLines, b.Lines), leaves.Bold)
		p.deep = float64(underBy * len(p.rows))
		if r.Under != "" {
			p.deep += itemUnder
		}
		if r.Line != "" {
			p.deep += itemUnder
		}
		if r.BeforeUnder != "" {
			p.deep = math.Max(p.deep, underBy+itemUnder)
		}
		p.tall = math.Max(low, p.deep+itemAir)
		out = append(out, p)
	}
	return out
}

// tallest is the height of the tallest column.
func (b items) tallest(of []itemPut) (sum float64) {
	for c := range slices.Chunk(of, b.down()) {
		own := 0.0
		for _, p := range c {
			own += p.tall
		}
		sum = math.Max(sum, own)
	}
	return sum
}

func (b items) high(w float64, _ int) float64 { return b.tallest(b.put(b.each(w))) }
func (b items) most(w float64, z int) float64 {
	most := itemMost
	if b.Most > 0 {
		most = b.Most
	}
	return math.Max(b.high(w, z), float64(most*b.down()))
}

func (b items) draw(x, y, w, h float64, z int) {
	each := b.each(w)
	put := b.put(each)
	more := (h - b.tallest(put)) / float64(b.down())
	for i, p := range put {
		column, row := i/b.down(), i%b.down()
		at := y
		for _, q := range put[i-row : i] {
			at += q.tall + more
		}
		b.item(p, x+(each+itemNext)*float64(column), at, each, p.tall+more)
	}
}

func (b items) item(p itemPut, x, y, w, tall float64) {
	const apart, beforeBy = 16, 38
	at := y + (tall-p.deep)/2 + 32
	first := float64(b.First)
	if p.Before != "" {
		rows := []string{p.Before}
		if p.BeforeUnder == "" {
			_, rows = b.s.fitted(p.Before, itemUnderPx, first-apart, atlas.LeastPx, 2, leaves.Plain)
		}
		for i, r := range rows {
			b.s.fit(r, x, at+beforeBy*float64(i), first-apart, itemUnderPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
		}
	}
	if p.BeforeUnder != "" {
		b.s.fit(p.BeforeUnder, x, at+beforeBy, first-apart, itemUnderPx, atlas.LeastPx, leaves.Slanted, leaves.Start, theme.Black)
	}
	next := b.s.lines(p.rows, x+first, at, p.room, p.px, underBy, leaves.Bold, leaves.Start)
	next -= 2
	if p.Under != "" {
		b.s.fit(p.Under, x+first, next, p.room, itemUnderPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
		next += itemUnder
	}
	if p.Line != "" {
		b.s.fit(p.Line, x+first, next, p.room, itemUnderPx, atlas.LeastPx, leaves.Slanted, leaves.Start, theme.Black)
	}
	mid := y + tall/2
	if p.End != "" {
		b.s.say(p.End, x+w-p.end, mid+13, w, namedPx, leaves.Bold, leaves.End, theme.Black)
	}
	if p.Picture.Has() {
		const air, off = 8, 16
		b.s.photo(p.Picture, inBox(p.Picture, rectOf(x+w-p.end, y+air, pictureWide-off, tall-air-air)))
	}
	if p.Act.Does() {
		b.s.opens(x+w-itemOpens+18, mid)
		b.s.does(rectOf(x, y, w, tall), p.Act)
	}
	b.s.rule(x, y+tall, w)
}

// settings are dials: values between arrows with their limits under them.
type settings struct {
	plain
	leaves.Settings
}

const settingTall, settingStep = 108, 124

func (b settings) high(float64, int) float64 {
	return float64(settingStep*len(b.Rows) - (settingStep - settingTall))
}
func (b settings) most(w float64, z int) float64 { return b.high(w, z) }
func (b settings) draw(x, y, w, _ float64, _ int) {
	const arrow, apart, inside = 90, 20, 95
	const labelPx, valuePx, limitPx = 32, 42, 30
	for _, row := range b.Rows {
		each := (w - apart*float64(len(row)-1)) / float64(len(row))
		for i, of := range row {
			at := x + (each+apart)*float64(i)
			b.s.arrow(rectOf(at, y, arrow, settingTall), -1, of.Less)
			b.s.arrow(rectOf(at+each-arrow, y, arrow, settingTall), 1, of.More)
			mid, room := at+each/2, each-inside-inside
			b.s.fit(of.Label, mid, y+29, room, labelPx, atlas.LeastPx, leaves.Plain, leaves.Middle, theme.Black)
			b.s.fit(of.Value, mid, y+71, room, valuePx, atlas.LeastPx, leaves.Bold, leaves.Middle, theme.Black)
			b.s.fit(of.Limits, mid, y+105, room, limitPx, atlas.LeastPx, leaves.Plain, leaves.Middle, theme.Black)
		}
		y += settingStep
	}
}

// key is fills with what they stand for.
type key struct {
	plain
	leaves.Key
}

const keyStep, keyPx = 50, 34

func (b key) down() int {
	across := max(1, b.Across)
	return (len(b.Rows) + across - 1) / across
}
func (b key) high(float64, int) float64     { return float64(keyStep * b.down()) }
func (b key) most(w float64, z int) float64 { return b.high(w, z) }
func (b key) draw(x, y, w, _ float64, _ int) {
	const swatch, tall, words, edge, apart = 58, 38, 72, 3, 16
	each := w / float64(max(1, b.Across))
	for i, r := range b.Rows {
		at, down := x+each*float64(i/b.down()), y+keyStep*float64(i%b.down())
		b.s.box(at, down+4, swatch, tall, r.Fill, edge)
		room := each - words - apart
		if r.End != "" {
			b.s.say(r.End, at+each-apart, down+35, room, keyPx, leaves.Bold, leaves.End, theme.Black)
			room -= b.s.width(r.End, keyPx, leaves.Bold) + apart
		}
		b.s.fit(r.Words, at+words, down+35, room, keyPx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
	}
}
