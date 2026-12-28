package leaf

import (
	"image"
	"image/color"
	"math"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// styles are the fonts of the looks.
var styles = map[leaves.Looks]canvas.Style{leaves.Plain: canvas.Sans, leaves.Bold: canvas.SansBold, leaves.Slanted: canvas.SerifItalic, leaves.Titled: canvas.SerifBold}

var anchors = map[leaves.Anchor]canvas.Anchor{leaves.Start: canvas.Start, leaves.Middle: canvas.Middle, leaves.End: canvas.End}

// spare is how far words may reach past their room before they are cut: what rounding adds.
const spare = 2

type wordKey struct {
	word  string
	px    int
	looks leaves.Looks
}

// width is how wide words are. That of each word is kept, since a column is measured at many sizes.
func (s *setter) width(words string, px int, looks leaves.Looks) (w float64) {
	for i, word := range strings.Split(words, " ") {
		if i > 0 {
			w += s.wordWidth(" ", px, looks)
		}
		w += s.wordWidth(word, px, looks)
	}
	return w
}

func (s *setter) wordWidth(word string, px int, looks leaves.Looks) float64 {
	key := wordKey{word, px, looks}
	w, known := s.p.widths[key]
	if !known {
		if strings.ContainsFunc(word, func(r rune) bool { return !s.p.has(r) }) {
			s.Cut = append(s.Cut, word+" has a letter the font has not")
		}
		w = float64(s.WidthOf(word, px, styles[looks]))
		s.p.widths[key] = w
	}
	return w
}

// broken is words in lines no longer than room.
func (s *setter) broken(words string, px int, room float64, looks leaves.Looks) (lines []string) {
	var row []string
	wide, space := 0.0, s.wordWidth(" ", px, looks)
	for _, w := range strings.Fields(words) {
		own := s.wordWidth(w, px, looks)
		if len(row) > 0 && wide+space+own > room {
			lines, row, wide = append(lines, strings.Join(row, " ")), nil, 0
		}
		if len(row) > 0 {
			wide += space
		}
		row, wide = append(row, w), wide+own
	}
	return append(lines, strings.Join(row, " "))
}

// fitted is words as large as they go on one line, else on as few of most lines as it takes: their size
// and the lines.
func (s *setter) fitted(words string, px int, room float64, least, most int, looks leaves.Looks) (int, []string) {
	for n := 1; n <= most; n++ {
		for z := px; z >= least; z-- {
			if rows := s.broken(words, z, room, looks); len(rows) <= n && s.widest(rows, z, looks) <= room {
				return z, rows
			}
		}
	}
	return least, s.broken(words, least, room, looks)
}

func (s *setter) widest(rows []string, px int, looks leaves.Looks) (w float64) {
	for _, r := range rows {
		w = math.Max(w, s.width(r, px, looks))
	}
	return w
}

// say draws one line; one longer than its room is told.
func (s *setter) say(words string, x, y, room float64, px int, looks leaves.Looks, a leaves.Anchor, ink color.RGBA) {
	if s.width(words, px, looks) > room+spare {
		s.Cut = append(s.Cut, words)
	}
	s.Say(words, image.Pt(whole(x), whole(y)), px, styles[looks], ink, anchors[a])
}

// fit is say at the largest size from px down to least that fits.
func (s *setter) fit(words string, x, y, room float64, px, least int, looks leaves.Looks, a leaves.Anchor, ink color.RGBA) {
	for px > least && s.width(words, px, looks) > room {
		px--
	}
	s.say(words, x, y, room, px, looks, a, ink)
}

// lines draws rows from a baseline, step apart; it answers the next baseline.
func (s *setter) lines(rows []string, x, y, room float64, px, step int, looks leaves.Looks, a leaves.Anchor) float64 {
	for _, r := range rows {
		s.say(r, x, y, room, px, looks, a, theme.Black)
		y += float64(step)
	}
	return y
}

func whole(v float64) int { return int(math.Round(v)) }

// step is from one line of so many pixels to the next, so many times their size.
func step(px int, by float64) int { return whole(float64(px) * by) }

func rectOf(x, y, w, h float64) image.Rectangle {
	return image.Rect(whole(x), whole(y), whole(x+w), whole(y+h))
}

// rule is the fine line under a row.
func (s *setter) rule(x, y, w float64) {
	const wide = 2
	s.Fill(rectOf(x, y-wide/2, w, wide), theme.Line)
}
