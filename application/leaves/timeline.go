package leaves

import (
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/domain/dates"
)

// Dated is a moment on a line of time: what a tap on it opens, whether it is listed beside the line.
type Dated struct {
	Year   int
	Listed bool
	Act    Act
}

// Band is a row of a line of time.
type Band struct {
	Name string
	Of   []Dated // in the order of their years
}

// Timeline is moments along lines of time, a line for each band, that change their pace where they are
// marked. Marked are the years written besides those where the pace changes.
type Timeline struct {
	Pace   dates.Pace
	Marked []int
	Bands  []Band
	Left   float64 // the room for the names
}

// gathering is the marks with no room beside one another, drawn as one.
type gathering struct {
	of []Dated
	x  float64
}

func (g gathering) wide() float64 {
	const one, about, digit = 13, 26, 19
	if len(g.of) == 1 {
		return one
	}
	return about + digit*float64(len(strconv.Itoa(len(g.of))))
}

// gathered are the marks of one band, across a line w wide.
func gathered(of []Dated, at func(int) float64, w float64) (out []gathering) {
	const apart = 5
	for _, d := range of {
		out = append(out, gathering{[]Dated{d}, at(d.Year)})
	}
	for i := 0; i < len(out)-1; {
		a, b := out[i], out[i+1]
		if b.x-a.x >= (a.wide()+b.wide())/2+apart {
			i++
			continue
		}
		n, m := float64(len(a.of)), float64(len(b.of))
		one := gathering{append(slices.Clone(a.of), b.of...), (a.x*n + b.x*m) / (n + m)}
		out = slices.Replace(out, i, i+2, one)
		i = max(0, i-1) // it may now touch the one before it
	}
	for i, g := range out {
		half := g.wide() / 2
		out[i].x = math.Max(half, math.Min(g.x, w-half))
	}
	return out
}

// between is half way from the end of one mark to the start of the next.
func between(a, b gathering) float64 { return (a.x + a.wide()/2 + b.x - b.wide()/2) / 2 }

func yearly(v int) string {
	if v < 0 {
		return strconv.Itoa(-v) + " BC"
	}
	return strconv.Itoa(v)
}

// Draw is the drawing of it, its key over and under the lines.
func (t Timeline) Draw(r Room) (out []Mark) {
	const (
		head, foot              = 86, 50 // over and under the lines
		stepY, yearUp           = 30, 14
		keyY, swatch            = 72, 30
		nameRoom, countOff      = 90, 20
		nameBy, nameAir         = 34.0, 12 // from one line of a name to the next; what the band keeps free
		inside, deep            = 11, 42
		thin, line, pace        = 2, 4, 5
		footY, markWide, wordsX = 40, 13, 32
		reach                   = 12 // how far beyond a mark a tap still finds it
	)
	w := r.W - t.Left
	at := func(year int) float64 { return t.Pace.At(year) * w }
	high := (r.H - head - foot) / float64(len(t.Bands))
	end := r.H - foot
	out = append(out, Text{Words: "One step is", X: 0, Y: stepY, Px: smallPx}, Box(0, keyY-24, swatch, swatch, Fill{Hue: Yellow}, line),
		Text{Words: "listed", X: 40, Y: keyY, Px: smallPx}, Text{Words: "moments", X: t.Left - countOff, Y: keyY, Px: smallPx, Anchor: End})
	for i, p := range t.Pace {
		a, b := t.Left+at(p.From), t.Left+at(p.To)
		out = append(out, Text{Words: strconv.Itoa(p.Step) + " years", X: (a + b) / 2, Y: stepY, Px: smallPx, Anchor: Middle, Room: b - a})
		for v := p.From + p.Step; v < p.To; v += p.Step {
			out = append(out, Line(t.Left+at(v), head, t.Left+at(v), end, thin, Grey))
		}
		stands := Middle
		if i == 0 {
			stands = Start
		} else {
			out = append(out, Line(a, head-6, a, end, pace, ""))
		}
		out = append(out, Text{Words: yearly(p.From), X: a, Y: head - yearUp, Px: smallPx, Looks: Bold, Anchor: stands})
	}
	for _, v := range t.Marked {
		stands := Middle
		if v == t.Pace[len(t.Pace)-1].To {
			stands = End
		}
		out = append(out, Text{Words: yearly(v), X: t.Left + at(v), Y: head - yearUp, Px: smallPx, Looks: Bold, Anchor: stands})
	}
	for i, b := range t.Bands {
		y := head + high*float64(i)
		mid := y + high/2
		lines := r.Broken(b.Name, titlePx, Bold, t.Left-nameRoom)
		if high < nameBy*float64(len(lines))+nameAir {
			lines = []string{b.Name}
		}
		for k, l := range lines {
			out = append(out, Text{Words: l, X: 0, Y: mid + 12 - nameBy/2*float64(len(lines)-1) + nameBy*float64(k), Px: titlePx, Least: smallPx, Looks: Bold, Room: t.Left - nameRoom + 10})
		}
		out = append(out, Text{Words: strconv.Itoa(len(b.Of)), X: t.Left - countOff, Y: mid + 13, Px: titlePx, Anchor: End},
			Line(0, y, r.W, y, thin, ""), Line(t.Left, mid, r.W, mid, line, ""))
		marks := gathered(b.Of, at, w)
		for k, g := range marks {
			hue, wide, x := White, g.wide(), t.Left+g.x
			if len(g.of) == 1 {
				hue = Red
			}
			first := g.of[0]
			for _, d := range g.of {
				if d.Listed {
					hue = Yellow
				}
			}
			if len(g.of) == 1 {
				out = append(out, Box(x-wide/2, y+inside, wide, high-inside-inside, Fill{Hue: hue}, thin))
			} else {
				out = append(out, Box(x-wide/2, mid-deep/2, wide, deep, Fill{Hue: hue}, line), Text{Words: strconv.Itoa(len(g.of)), X: x, Y: mid + 11, Px: smallPx, Looks: Bold, Anchor: Middle})
			}
			from, to := g.x-wide/2-reach, g.x+wide/2+reach
			if k > 0 {
				from = math.Max(from, between(marks[k-1], g))
			}
			if k < len(marks)-1 {
				to = math.Min(to, between(g, marks[k+1]))
			}
			out = append(out, Tap{X: t.Left + from, Y: y, W: to - from, H: high, Act: first.Act})
		}
	}
	return append(out, Line(0, end, r.W, end, thin, ""), Box(4, end+14, markWide, swatch, Fill{Hue: Red}, thin),
		Text{Words: "one moment; a number stands for that many with no room beside one another", X: wordsX, Y: end + footY, Px: smallPx, Room: r.W - wordsX, Least: smallPx})
}
