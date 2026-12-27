package atlas

import (
	"image"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Flow is where a passage runs beside a picture, then under it where it is longer: Beside has
// lines down to Turn, Under from there to Foot.
type Flow struct {
	Beside, Under Column
	Turn, Foot    int
}

// Said is a paragraph of a flow; an aside is a smaller one of a size of its own.
type Said struct {
	Words string
	Aside bool
}

// AsidePx is the size of an aside.
const AsidePx = AxisPx + 2

// Legible is words with a sign that something is left out in place of the letters of a script
// the fonts have not.
func Legible(words string, has func(rune) bool) string {
	const gone = '…'
	var out []rune
	for _, l := range words {
		if !has(l) {
			l = gone
		}
		if l != gone || len(out) == 0 || out[len(out)-1] != gone {
			out = append(out, l)
		}
	}
	return string(out)
}

// flowLine is a line of a flow in its place.
type flowLine struct {
	words string
	at    image.Point
	px    int
}

// Flowed draws paragraphs beside a picture, then under it, as large as they may be from one
// size to another; it answers where they end.
func (s *Sheet) Flowed(of []Said, f Flow, from, to int) int {
	lines, end := s.flowing(of, f, from)
	for px := from - 1; px >= to && end > f.Foot; px-- {
		lines, end = s.flowing(of, f, px)
	}
	if end > f.Foot {
		s.Cut = append(s.Cut, of[0].Words)
	}
	for _, l := range lines {
		s.Say(l.words, l.at, l.px, canvas.Sans, theme.Black, canvas.Start)
	}
	return end
}

// flowing are the lines of paragraphs in a size and where the last one's letters end. With no
// column Under all of them stand in the one Beside.
func (s *Sheet) flowing(of []Said, f Flow, px int) (lines []flowLine, end int) {
	const under, apart = 12, 14 // what letters reach below their line; over a paragraph after another
	col, y := f.Beside, f.Beside.TitleY
	for i, p := range of {
		size := px
		if p.Aside {
			size = AsidePx
		}
		step := size * 4 / 3
		if i > 0 {
			y += apart
		}
		for words := strings.Fields(p.Words); len(words) > 0; y += step {
			if col.X == f.Beside.X && f.Under.Room > 0 && y > f.Turn {
				col, y = f.Under, max(y, f.Turn+size+apart)
			}
			n := 1
			for n < len(words) && s.WidthOf(strings.Join(words[:n+1], " "), size, canvas.Sans) <= col.Room {
				n++
			}
			row := strings.Join(words[:n], " ")
			if s.WidthOf(row, size, canvas.Sans) > col.Room {
				s.Cut = append(s.Cut, row)
			}
			lines, words, end = append(lines, flowLine{row, image.Pt(col.X, y), size}), words[n:], y+under
		}
	}
	return lines, end
}

// FlowEnd is where paragraphs would end in a size, drawn nowhere.
func (s *Sheet) FlowEnd(of []Said, f Flow, px int) int {
	cut := s.Cut
	_, end := s.flowing(of, f, px)
	s.Cut = cut
	return end
}
