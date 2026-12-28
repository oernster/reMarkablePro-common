package leaves

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Label names a place on a drawing from the column at one side of it.
type Label struct {
	Words string
	Right bool
	To    [2]float64
}

// Broken is words in lines no longer than room.
func (r Room) Broken(words string, px int, looks Looks, room float64) (lines []string) {
	row := ""
	for _, w := range strings.Fields(words) {
		longer := strings.TrimSpace(row + " " + w)
		if row != "" && r.Width(longer, px, looks) > room {
			lines, longer = append(lines, row), w
		}
		row = longer
	}
	return append(lines, row)
}

// Named are labels in the two columns beside a drawing, each with its number and a thin line to its
// place. They stand between top and foot; most is how wide a name may be.
func Named(r Room, labels []Label, top, foot, most float64) (out []Mark) {
	const px, step, least, apart = 36, 40, 54, 10
	const inside, to, air, round, drop = 28, 40, 8, 25, 12
	type row struct {
		y, tall float64
		lines   []string
		to      [2]float64
	}
	n := 0
	for _, right := range []bool{false, true} {
		var rows []row
		for _, l := range labels {
			if l.Right == right {
				lines := r.Broken(l.Words, px, Bold, most)
				rows = append(rows, row{l.To[1], math.Max(least, step*float64(len(lines))) + apart, lines, l.To})
			}
		}
		slices.SortStableFunc(rows, func(a, b row) int { return cmpFloat(a.y, b.y) })
		for i := range rows { // none higher than the one before it lets it be
			lowest := top + rows[i].tall/2
			if i > 0 {
				lowest = rows[i-1].y + (rows[i-1].tall+rows[i].tall)/2
			}
			rows[i].y = math.Max(rows[i].y, lowest)
		}
		end := foot
		for i := len(rows) - 1; i >= 0; i-- { // none lower than what is under it lets it be
			rows[i].y = math.Min(rows[i].y, end-rows[i].tall/2)
			end = rows[i].y - rows[i].tall/2
		}
		x, side, anchor := float64(inside), 1.0, Start
		if right {
			x, side, anchor = r.W-inside, -1, End
		}
		for _, l := range rows {
			n++
			wide := 0.0
			for _, t := range l.lines {
				wide = math.Max(wide, r.Width(t, px, Bold))
			}
			edge := x + side*(to+wide+air)
			out = append(out, Line(edge, l.y, l.to[0], l.to[1], 10, White), Line(edge, l.y, l.to[0], l.to[1], 3, ""),
				Disc{X: l.to[0], Y: l.to[1], R: 9, Fill: Fill{Hue: Black}},
				Disc{X: x, Y: l.y, R: round, Fill: Fill{Hue: White}, Edge: dotEdge}, Text{Words: strconv.Itoa(n), X: x, Y: l.y + drop, Px: tickPx, Looks: Bold, Anchor: Middle})
			for i, t := range l.lines {
				out = append(out, Text{Words: t, X: x + side*to, Y: l.y + px*.36 + step*(float64(i)-float64(len(l.lines)-1)/2), Px: px, Looks: Bold, Anchor: anchor})
			}
		}
	}
	return out
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// Atom is one of a molecule: its sign and where it stands in the plane, up being more.
type Atom struct {
	Sign   string
	X, Y   float64
	Marked bool // ringed
}

// Bond joins two atoms by their places in the list; Order is 2 for a double one.
type Bond struct{ A, B, Order int }

// Molecule is a molecule drawn flat.
type Molecule struct {
	Atoms []Atom
	Bonds []Bond
}

// atomLooks are how an atom of each element is drawn; one of another element as carbon is.
var atomLooks = map[string]struct {
	hue, ink string
	round    float64
}{"C": {Black, White, 38}, "N": {Blue, White, 38}, "O": {Red, Black, 38}, "H": {White, Black, 26}, "S": {Yellow, Black, 38}}

// Draw is the drawing of a molecule, its atoms lettered where they are large enough.
func (m Molecule) Draw(r Room) (out []Mark) {
	const around, unit = 90, 150 // the air about it; the scale at which an atom is as large as its looks say
	const marked, gap, thick, thin, fine, small = 62, 9, 9, 4, 3, 7
	const letter, light = 44, 32
	west, east, south, north := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, a := range m.Atoms {
		west, east, south, north = math.Min(west, a.X), math.Max(east, a.X), math.Min(south, a.Y), math.Max(north, a.Y)
	}
	s := math.Min((r.W-around)/(east-west), (r.H-around)/(north-south))
	at := func(i int) [2]float64 {
		a := m.Atoms[i]
		return [2]float64{r.W/2 + (a.X-(east+west)/2)*s, r.H/2 - (a.Y-(north+south)/2)*s}
	}
	big := s / unit
	for i, a := range m.Atoms {
		if p := at(i); a.Marked {
			out = append(out, Disc{X: p[0], Y: p[1], R: marked * big, Fill: Fill{Hue: Yellow}, Edge: axisEdge})
		}
	}
	for _, b := range m.Bonds {
		p, q := at(b.A), at(b.B)
		long := math.Hypot(q[0]-p[0], q[1]-p[1])
		nx, ny := -(q[1]-p[1])/long*gap*big, (q[0]-p[0])/long*gap*big
		sides := []float64{0}
		if b.Order == 2 {
			sides = []float64{-1, 1}
		}
		for _, k := range sides {
			out = append(out, Line(p[0]+nx*k, p[1]+ny*k, q[0]+nx*k, q[1]+ny*k, math.Max(thin, thick*big), ""))
		}
	}
	for i, a := range m.Atoms {
		look, known := atomLooks[a.Sign]
		if !known {
			look = atomLooks["C"]
		}
		p, round, edge, px := at(i), look.round*big, float64(fine), letter
		if big > .5 {
			edge = thin
		}
		if a.Sign == "H" {
			px = light
		}
		out = append(out, Disc{X: p[0], Y: p[1], R: math.Max(round, small), Fill: Fill{Hue: look.hue}, Edge: edge})
		if round > float64(px)*.42 {
			out = append(out, Text{Words: a.Sign, X: p[0], Y: p[1] + float64(px)*.36, Px: px, Looks: Bold, Anchor: Middle, Ink: look.ink})
		}
	}
	return out
}
