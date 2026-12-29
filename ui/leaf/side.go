package leaf

import (
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// side is things side by side.
type side struct {
	plain
	leaves.Side
}

const (
	sideHead               = 66
	sidePx, sideRows       = 36, 4 // what a cell says is this large; on so many lines at the most
	sideBy, sideAir        = 42, 16
	sideInside, sideBeside = 14, 24 // before the words of a cell; what of its width is not theirs
)

// first is how wide the names of the rows are.
func (b side) first(w float64) float64 {
	const least, after = .25, 24
	out := w * least
	for _, r := range b.Rows {
		out = math.Max(out, b.s.width(r.Label, sidePx, leaves.Plain)+after)
	}
	return out
}

func (b side) each(w float64) float64 { return (w - b.first(w)) / float64(len(b.Heads)) }

// lines is on how many a cell may go in a column whose words are of a size: fewer where they had to be smaller, one
// where they are the least.
func lines(z int) int { return min(sideRows, max(1, z-leastPx+1)) }

// said is what a cell says in type with its size: on one line where it goes there, else on as few as it takes. What
// goes on no more lines than there are ends in three points.
func (b side) said(c leaves.Cell, w float64, z int) (int, []string) {
	most := lines(z)
	px, rows := b.s.fitted(c.Words.Typed, sidePx, w, atlas.LeastPx, most, leaves.Bold)
	if len(rows) > most {
		rows = append(rows[:most-1:most-1], rows[most-1]+" "+rows[most])
	}
	for i, r := range rows {
		rows[i], _ = b.s.short(r, w, px, leaves.Bold)
	}
	return px, rows
}

// deep is how high each row stands at the least.
func (b side) deep(w float64, z int) (out []float64, sum float64) {
	low, _ := limits(b.Low, b.Most, 58, 92)
	room := b.each(w) - sideBeside
	for _, r := range b.Rows {
		most := low
		for _, c := range r.Cells {
			if c.Words.Typed != "" {
				if _, rows := b.said(c, room, z); len(rows) > 1 {
					most = math.Max(most, float64(sideBy*len(rows)+sideAir))
				}
			}
		}
		out, sum = append(out, most), sum+most
	}
	return out, sum
}

func (b side) high(w float64, z int) float64 {
	_, sum := b.deep(w, z)
	return sideHead + sum
}

func (b side) most(w float64, z int) float64 {
	_, most := limits(b.Low, b.Most, 58, 92)
	return math.Max(b.high(w, z), sideHead+most*float64(len(b.Rows)))
}

func (b side) draw(x, y, w, h float64, z int) {
	const headPx, labels, headDown, under, line = 40, 4, 44, 62, 5
	first, each := b.first(w), b.each(w)
	for i, t := range b.Heads {
		b.s.words(t, x+first+each*float64(i)+sideInside, y+headDown, each-sideBeside, headPx, leaves.Bold)
	}
	b.s.Fill(rectOf(x, y+under, w, line), theme.Black)
	deep, sum := b.deep(w, z)
	more, at := (h-sideHead-sum)/float64(len(b.Rows)), y+sideHead
	for k, r := range b.Rows {
		step := deep[k] + more
		mid := at + step/2
		b.s.fit(r.Label, x+labels, mid+baselineDown, first-sideInside, sidePx, atlas.LeastPx, leaves.Plain, leaves.Start, theme.Black)
		for i, c := range r.Cells {
			b.cell(c, x+first+each*float64(i)+sideInside, mid, each-sideBeside, z)
		}
		at += step
		b.s.rule(x, at, w)
	}
	for i := range b.Heads {
		b.s.Fill(rectOf(x+first+each*float64(i), y, rowRule, at-y), theme.Line)
	}
}

// cell draws what one of the things says about the middle of its row.
func (b side) cell(c leaves.Cell, x, mid, w float64, z int) {
	switch {
	case c.Rating != leaves.NoRating:
		b.s.rated(x, mid, c.Rating, c.Most)
	case len(c.Words.Strokes) > 0:
		b.s.words(c.Words, x, mid+baselineDown, w, sidePx, leaves.Bold)
	case c.Has():
		px, rows := b.said(c, w, z)
		b.s.lines(rows, x, mid+baselineDown-sideBy*float64(len(rows)-1)/2, w, px, sideBy, leaves.Bold, leaves.Start)
	default:
		b.s.fit(leaves.NotWritten, x, mid+missedBaseline, w, missedPx, atlas.LeastPx, leaves.Slanted, leaves.Start, theme.Black)
	}
}
