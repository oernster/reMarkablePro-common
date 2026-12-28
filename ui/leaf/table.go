package leaf

import (
	"math"
	"slices"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/theme"
)

// table has heads over columns: the first stands to the left, the others to the right.
type table struct {
	plain
	leaves.Table
	shares []float64
}

const (
	cellPx, cellBy   = 36, 42
	cellIn, cellAir  = 14, 14
	cellLow, cellTop = 54, 92
	tableHeadPx      = 32
	tableHeadBy      = 40
	tableHeadAir     = 14
)

func newTable(s *setter, b leaves.Table) table {
	t := table{plain: plain{s}, Table: b}
	all := 0.0
	for _, v := range b.Shares {
		all += v
	}
	for _, v := range b.Shares {
		t.shares = append(t.shares, v/all)
	}
	if t.Px == 0 {
		t.Px = cellPx
	}
	if t.Low == 0 {
		t.Low = cellLow
	}
	if t.Most == 0 {
		t.Most = cellTop
	}
	return t
}

// act is what a tap on a row asks for.
func (b table) act(row int) leaves.Act {
	if row < len(b.Acts) {
		return b.Acts[row]
	}
	return leaves.Act{}
}

// cells is the width the columns share: all of it but the room of the arrows, where a row has one.
func (b table) cells(w float64) float64 {
	if slices.ContainsFunc(b.Acts, leaves.Act.Does) {
		return w - itemOpens
	}
	return w
}

func (b table) cell(words string, w float64, column int) []string {
	return b.s.broken(words, b.Px, b.cells(w)*b.shares[column]-cellIn, leaves.Plain)
}

// head is the heads in lines, with how many the longest has.
func (b table) head(w float64) (heads [][]string, most int) {
	for i, h := range b.Heads {
		rows := b.s.broken(h, tableHeadPx, b.cells(w)*b.shares[i]-cellIn, leaves.Bold)
		heads, most = append(heads, rows), max(most, len(rows))
	}
	return heads, most
}

func (b table) deep(w float64) (out []float64) {
	for _, r := range b.Rows {
		lines := 1
		for i, v := range r {
			lines = max(lines, len(b.cell(v, w, i)))
		}
		out = append(out, math.Max(float64(b.Low), float64(cellAir+cellBy*lines)))
	}
	return out
}

func (b table) high(w float64, _ int) float64 {
	_, lines := b.head(w)
	sum := float64(tableHeadBy*lines + tableHeadAir)
	for _, d := range b.deep(w) {
		sum += d
	}
	return sum
}

func (b table) most(w float64, z int) float64 {
	_, lines := b.head(w)
	return math.Max(b.high(w, z), float64(tableHeadBy*lines+tableHeadAir+b.Most*len(b.Rows)))
}

func (b table) draw(x, y, w, h float64, z int) {
	const edge, thick = 6, 4
	more := (h - b.high(w, z)) / float64(len(b.Rows))
	cells := b.cells(w)
	column := func(i int) (at, room float64, a leaves.Anchor) {
		room = cells * b.shares[i]
		if i == 0 {
			return x + thick, room - thick, leaves.Start
		}
		at = x
		for _, v := range b.shares[:i+1] {
			at += cells * v
		}
		return at - edge, room, leaves.End
	}
	heads, n := b.head(w)
	for i, rows := range heads {
		at, room, a := column(i)
		b.s.lines(rows, at, y+tableHeadPx+float64(tableHeadBy*(n-len(rows))), room, tableHeadPx, tableHeadBy, leaves.Bold, a)
	}
	y += float64(tableHeadBy*n + edge)
	b.s.Fill(rectOf(x, y-thick/2, w, thick), theme.Black)
	y += thick
	for r, deep := range b.deep(w) {
		tall := deep + more
		if b.Mark != "" && b.Rows[r][0] == b.Mark {
			b.s.Fill(rectOf(x, y, w, tall), theme.Yellow)
		}
		for i, v := range b.Rows[r] {
			at, room, a := column(i)
			rows := b.cell(v, w, i)
			b.s.lines(rows, at, y+tall/2+.36*float64(b.Px)-cellBy*float64(len(rows)-1)/2, room, b.Px, cellBy, leaves.Plain, a)
		}
		if act := b.act(r); act.Does() {
			b.s.opens(x+w-arrowBack, y+tall/2)
			b.s.does(rectOf(x, y, w, tall), act)
		}
		y += tall
		b.s.rule(x, y, w)
	}
}

// split is columns side by side within a column.
type split struct {
	s     *setter
	of    leaves.Split
	parts [][]piece
	apart float64
}

func newSplit(s *setter, b leaves.Split) *split {
	const usual = 40
	out := &split{s: s, of: b, apart: usual}
	if b.Gap > 0 {
		out.apart = float64(b.Gap)
	}
	for _, p := range b.Parts {
		out.parts = append(out.parts, s.pieces(p.Blocks))
	}
	return out
}

func (b *split) weight() float64 { return b.of.Weight }

func (b *split) high(w float64, z int) (h float64) {
	for i, each := range shares(b.of.Parts, w, b.apart) {
		h = math.Max(h, needed(b.parts[i], each, z))
	}
	return h
}

func (b *split) most(w float64, z int) (h float64) {
	for i, each := range shares(b.of.Parts, w, b.apart) {
		sum := gap * float64(len(b.parts[i])-1)
		for _, p := range b.parts[i] {
			sum += p.most(each, z)
		}
		h = math.Max(h, sum)
	}
	return h
}

func (b *split) draw(x, y, w, h float64, z int) {
	for i, each := range shares(b.of.Parts, w, b.apart) {
		b.s.set(b.parts[i], x, y, each, h, z)
		x += each + b.apart
	}
}
