package atlas

import (
	"image"
	"slices"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// HeadBar is how tall a heading that Barred draws over figures is.
const HeadBar = 52

// Passage is where words go that may take what room there is, down to Foot, no larger than
// Px. TitleY is the baseline of the first line.
type Passage struct {
	Column
	Foot, Px int
}

// Columned are n columns from the top of r.
func Columned(r image.Rectangle, n int) (out []Column) {
	const apart = 40
	for _, c := range Grid(r, n, 1, apart) {
		out = append(out, Column{X: c.Min.X, Room: c.Dx(), TitleY: c.Min.Y})
	}
	return out
}

// Card draws the box of one thing on a page of them.
func (s *Sheet) Card(r image.Rectangle) { s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black) }

// Word draws a few words in the middle of r.
func (s *Sheet) Word(words string, r image.Rectangle) {
	const px, step, inside = SmallPx, 50, 16
	lines := s.Broken(words, r.Dx()-inside-inside, px, canvas.Sans)
	y := r.Min.Y + r.Dy()/2 - (len(lines)-1)*step/2 + screens.LabelDrop(px)
	for _, l := range lines {
		s.Label(l, image.Pt(r.Min.X+r.Dx()/2, y), r.Dx(), px, canvas.Sans, canvas.Middle)
		y += step
	}
}

// Barred draws a heading over figures, white on black.
func (s *Sheet) Barred(r image.Rectangle, title string) {
	const inside, up = 16, 13
	s.Fill(r, theme.Black)
	room := r.Dx() - inside - inside
	px := s.Fitting(title, room, canvas.SansBold, KeyPx, AxisPx)
	if s.WidthOf(title, px, canvas.SansBold) > room {
		s.Cut = append(s.Cut, title)
	}
	s.Say(title, image.Pt(r.Min.X+inside, r.Max.Y-up), px, canvas.SansBold, theme.White, canvas.Start)
}

// Ruled draws a thin rule across a page.
func (s *Sheet) Ruled(from, to, y int) {
	const wide = 2
	s.Fill(image.Rect(from, y, to, y+wide), theme.Line)
}

// InTwo draws words about the height at.Y: on one line as large as px where that has room, on
// two smaller ones where it has not: broken between words, else after a hyphen too, else in
// a narrower hand.
func (s *Sheet) InTwo(words string, at image.Point, room, px int, st canvas.Style, a canvas.Anchor) {
	const near, air, most = 32, 12, 2 // from line to line; what one line leaves free
	if s.WidthOf(words, AxisPx, st) <= room-air {
		px = s.Fitting(words, room-air, st, px, AxisPx)
		s.Label(words, image.Pt(at.X, at.Y+screens.LabelDrop(px)), room, px, st, a)
		return
	}
	var lines []string
	loose := strings.ReplaceAll(words, "-", "- ")
	for _, try := range []struct {
		words string
		in    canvas.Style
	}{{words, st}, {loose, st}, {words, canvas.Sans}, {loose, canvas.Sans}} {
		st, lines = try.in, s.Broken(try.words, room, LeastPx, try.in)
		if len(lines) <= most && !slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, LeastPx, st) > room }) {
			break
		}
	}
	if len(lines) > most {
		s.Cut = append(s.Cut, words)
	}
	for i, l := range lines {
		l = strings.ReplaceAll(l, "- ", "-")
		s.Label(l, image.Pt(at.X, at.Y+screens.LabelDrop(LeastPx)+(i+i+1-len(lines))*near/2), room, LeastPx, st, a)
	}
}

// Parted is words in lines no longer than room. One that is longer still, as a formula is, is
// broken before a bracket or after a comma or what closes one with how many there are of it.
func (s *Sheet) Parted(words string, room, px int, st canvas.Style) (lines []string) {
	const before, after, many = "([", ",)]", "₀₁₂₃₄₅₆₇₈₉"
	for _, line := range s.Broken(words, room, px, st) {
		for s.WidthOf(line, px, st) > room {
			cut, last := 0, 0
			for i, r := range line {
				at := i
				if strings.ContainsRune(after, r) {
					at = len(line) - len(strings.TrimLeft(line[i+1:], many))
				} else if !strings.ContainsRune(before, r) {
					at = 0
				}
				if s.WidthOf(line[:i], px, st) <= room {
					if last = i; at > 0 && s.WidthOf(line[:at], px, st) <= room {
						cut = at
					}
				}
			}
			if cut == 0 {
				cut = max(last, 1)
			}
			lines, line = append(lines, strings.TrimSpace(line[:cut])), strings.TrimSpace(line[cut:])
		}
		lines = append(lines, line)
	}
	return lines
}

// lineOf is from a line of a size to the next; tallOf from the first line's foot to what the
// last one's letters reach below it.
func lineOf(px int) int { return px * 4 / 3 }

func (s *Sheet) tallOf(words string, room, px int) int {
	const under = 10
	return (len(s.Broken(words, room, px, canvas.Sans))-1)*lineOf(px) + under
}

// Passages draws whole passages one after another: those that must stand there as large as
// they may be, then as many more as have room.
func (s *Sheet) Passages(of []string, must int, at Passage) {
	if len(of) == 0 {
		return
	}
	first := func(n int) string { return strings.Join(of[:n], " ") }
	fits := func(n, px int) bool { return s.tallOf(first(n), at.Room, px) <= at.Foot-at.TitleY }
	n := max(1, must)
	for n > 1 && !fits(n, LeastPx) { // the rest is among all its figures
		n--
	}
	px := at.Px
	for px > LeastPx && !fits(n, px) {
		px--
	}
	for n < len(of) && fits(n+1, px) {
		n++
	}
	s.Para(first(n), image.Pt(at.X, at.TitleY), at.Room, 1+(at.Foot-at.TitleY)/lineOf(px), px, lineOf(px))
}
