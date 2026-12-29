package leaf

import (
	"fmt"
	"math"

	"remarkablepro-common/application/leaves"
)

// The sizes the words of a column may have and the air between two blocks.
const (
	mostPx  = 42
	easyPx  = 36 // sentences are left out before the words are made smaller than this
	leastPx = 34
	gap     = 22
	mostAir = 26 // more than gap where there is room to spare
)

// piece is a block as it is measured and drawn: w is the width it has, z the size of the column's words.
type piece interface {
	// high is the least height it takes; most the most that is of use to it.
	high(w float64, z int) float64
	most(w float64, z int) float64
	// weight is its share of the room left over, taken before those with none.
	weight() float64
	draw(x, y, w, h float64, z int)
}

// plain is a piece that takes what it needs and no more.
type plain struct{ s *setter }

func (plain) weight() float64 { return 0 }

// columns sets columns side by side. size is that of the words, 0 for the largest that fits each.
func (s *setter) columns(of []leaves.Column, x, y, w, h, apart float64, size int) {
	for i, each := range shares(of, w, apart) {
		s.column(of[i].Blocks, x, y, each, h, size)
		x += each + apart
	}
}

func shares(of []leaves.Column, w, apart float64) (out []float64) {
	all := 0.0
	for _, c := range of {
		all += c.Share
	}
	free := w - apart*float64(len(of)-1)
	for _, c := range of {
		out = append(out, free*c.Share/all)
	}
	return out
}

// column fills a place with blocks: the largest words that fit, then the drawings take the rest.
func (s *setter) column(blocks []leaves.Block, x, y, w, h float64, size int) {
	s.set(s.pieces(blocks), x, y, w, h, size)
}

// set is column for blocks that are measured already.
func (s *setter) set(of []piece, x, y, w, h float64, size int) {
	z := size
	if z == 0 {
		z = s.sized(of, w, h)
	}
	deep, free := make([]float64, len(of)), h-gap*float64(len(of)-1)
	for i, b := range of {
		deep[i] = b.high(w, z)
		free -= deep[i]
	}
	if free < -1 {
		s.Cut = append(s.Cut, fmt.Sprintf("a column that needs %.0f of %.0f", h-free, h))
	}
	for _, weighted := range []bool{true, false} {
		free = spread(of, deep, w, z, free, weighted)
	}
	air := gap + math.Min(mostAir, math.Max(0, free)/math.Max(1, float64(len(of)-1)))
	for i, b := range of {
		b.draw(x, y, w, deep[i], z)
		y += deep[i] + air
	}
}

// sized is the largest size at which a column fits, the last sentences of the longest passage being left
// out where only small words would.
func (s *setter) sized(of []piece, w, h float64) int {
	for {
		z := mostPx
		for z >= leastPx && needed(of, w, z) > h {
			z--
		}
		if z >= easyPx {
			return z
		}
		long := longest(of)
		if long == nil {
			return max(z, leastPx)
		}
		long.n--
	}
}

func needed(of []piece, w float64, z int) float64 {
	sum := gap * float64(len(of)-1)
	for _, b := range of {
		sum += b.high(w, z)
	}
	return sum
}

// longest is the longest passage that may lose a sentence; nil when there is none.
func longest(of []piece) (long *said) {
	take := func(p *said) {
		if p != nil && p.loose() && (long == nil || p.long() > long.long()) {
			long = p
		}
	}
	for _, b := range of {
		switch b := b.(type) {
		case *said:
			take(b)
		case *split:
			for _, part := range b.parts {
				take(longest(part))
			}
		}
	}
	return long
}

// spread gives blocks what is free, each up to the most it has a use for; it answers what is left.
func spread(of []piece, deep []float64, w float64, z int, free float64, weighted bool) float64 {
	const near = .5
	for range of { // each round fills one of them at the least
		var open []int
		total := 0.0
		for i, b := range of {
			if b.weight() > 0 == weighted && deep[i] < b.most(w, z)-near {
				open = append(open, i)
				total += share(b)
			}
		}
		if free < 1 || len(open) == 0 {
			break
		}
		given := 0.0
		for _, i := range open {
			add := math.Min(free*share(of[i])/total, of[i].most(w, z)-deep[i])
			deep[i] += add
			given += add
		}
		free -= given
	}
	return free
}

func share(b piece) float64 {
	if v := b.weight(); v > 0 {
		return v
	}
	return 1
}

// pieces are blocks ready to be measured.
func (s *setter) pieces(blocks []leaves.Block) (out []piece) {
	for _, b := range blocks {
		if p := s.piece(b); p != nil {
			out = append(out, p)
		}
	}
	return out
}

// piece is one of them; nil for none.
func (s *setter) piece(b leaves.Block) piece {
	own := plain{s}
	switch b := b.(type) {
	case leaves.Bar:
		return bar{own, b}
	case leaves.Say:
		return newSaid(s, b)
	case leaves.Note:
		return note{own, b}
	case leaves.Name:
		return name{own, b}
	case leaves.Facts:
		return facts{own, b}
	case leaves.See:
		return see{own, b}
	case leaves.Shot:
		return shot{s, b}
	case leaves.Draw:
		return drawn{s, b}
	case leaves.Items:
		return items{own, b}
	case leaves.Table:
		return newTable(s, b)
	case leaves.Split:
		return newSplit(s, b)
	case leaves.Settings:
		return settings{own, b}
	case leaves.Big:
		return big{own, b}
	case leaves.Told:
		return told{own, b}
	case leaves.Steps:
		return steps{own, b}
	case leaves.Key:
		return key{own, b}
	case leaves.Grid:
		return grid{s, b}
	case leaves.Warn:
		return warn{own, b}
	}
	return s.yours(b)
}

// yours is piece for the blocks of the reader's own pages.
func (s *setter) yours(b leaves.Block) piece {
	own := plain{s}
	switch b := b.(type) {
	case leaves.Pen:
		return pen{own, b}
	case leaves.Lines:
		return asked{own, b}
	case leaves.Rating:
		return rating{own, b}
	case leaves.Entries:
		return entries{own, b}
	case leaves.Side:
		return side{own, b}
	case leaves.Choices:
		return choices{own, b}
	case leaves.Keys:
		return board{own, b}
	case leaves.Pad:
		return pad{own, b}
	case leaves.Typed:
		return typed{own, b}
	}
	return nil
}
