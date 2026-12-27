package atlas

import (
	"image"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Set is a size of the rows of a record: its letters, from line to line and from the last line
// of a row to the first of the next.
type Set struct{ Px, Step, Air int }

// Record draws what a record says, row by row: a name, then its value on as many lines as it
// takes, with a rule under it. The names take so much of the room. It answers the baseline that a
// row more would have.
func (s *Sheet) Record(rows []atlas.Row, at Column, names int, as Set) int {
	return s.record(rows, at, names, as, true)
}

// RecordEnd is what Record answers, drawn nowhere.
func (s *Sheet) RecordEnd(rows []atlas.Row, at Column, names int, as Set) int {
	return s.record(rows, at, names, as, false)
}

func (s *Sheet) record(rows []atlas.Row, at Column, names int, as Set, draws bool) int {
	const under, beside = 18, 10 // the rule from the last line; what a name leaves free
	y := at.TitleY
	for _, r := range rows {
		lines := s.Parted(r.Value, at.Room-names, as.Px, canvas.Sans)
		if draws {
			s.Label(r.Label, image.Pt(at.X, y), names-beside, as.Px, canvas.SansBold, canvas.Start)
			for i, l := range lines {
				s.Label(l, image.Pt(at.X+names, y+as.Step*i), at.Room-names, as.Px, canvas.Sans, canvas.Start)
			}
		}
		y += as.Step * (len(lines) - 1)
		if draws {
			s.Ruled(at.X, at.X+at.Room, y+under)
		}
		y += as.Step + as.Air
	}
	return y
}

// Told draws whole sentences, one after another: the first must as large as they may be from one
// size to another, then as many more as have room. It answers where they end.
func (s *Sheet) Told(of []string, must int, f Flow, from, to int) int {
	if len(of) == 0 {
		return f.Beside.TitleY
	}
	n := min(max(1, must), len(of))
	said := func(n int) []Said { return []Said{{Words: strings.Join(of[:n], " ")}} }
	fits := func(n, px int) bool { return s.FlowEnd(said(n), f, px) <= f.Foot }
	px := from
	for px > to && !fits(n, px) {
		px--
	}
	for n < len(of) && fits(n+1, px) {
		n++
	}
	return s.Flowed(said(n), f, px, px)
}

// Tag draws a word that must be seen, white on black, about a baseline; it answers where it ends.
func (s *Sheet) Tag(word string, at image.Point, px int) int {
	const inside = 12
	const up, under = 0.95, 0.3 // of the size: how far the ground reaches over the line and under it
	end := at.X + s.WidthOf(word, px, canvas.SansBold) + inside + inside
	s.Fill(image.Rect(at.X, at.Y-int(up*float64(px)), end, at.Y+int(under*float64(px))), theme.Black)
	s.Say(word, image.Pt(at.X+inside, at.Y), px, canvas.SansBold, theme.White, canvas.Start)
	return end
}
