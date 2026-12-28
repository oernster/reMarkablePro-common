package compendium

import (
	"math"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/kitchen"
)

// fills tell the parts of the scaler apart.
var fills = [MostParts]leaves.Fill{
	{Hue: leaves.Orange, Pattern: "up"}, {Hue: leaves.Cyan}, {Hue: leaves.Yellow}, {Hue: leaves.Green, Pattern: "grid"}, {Hue: leaves.Purple, Pattern: "dots"}, {Hue: leaves.Red, Pattern: "level"},
}

var restFill, unknownFill = leaves.Fill{Hue: leaves.White}, leaves.Fill{Hue: leaves.White, Pattern: "up"}

// The lines a drawing is made of.
const (
	thinLine, line, boldLine = 4, 5, 10
	namePx, figurePx         = 40, 34
	leastPx                  = 30
)

// Amount is a part before and after a recipe is made more or less.
type Amount struct {
	Name          string
	Before, After float64
	Fill          leaves.Fill
}

// Amounts are parts as bars on one scale: each before, white, over after.
func Amounts(of []Amount) leaves.Drawing {
	const figures, nameDown, under, most, air, down = 250, 40, 56, 110, 16, 14
	return func(r leaves.Room) (out []leaves.Mark) {
		top := 1.0
		for _, a := range of {
			top = math.Max(top, math.Max(a.Before, a.After))
		}
		each := r.H / float64(len(of))
		deep := math.Min((each-under-air)/2, most)
		for i, a := range of {
			y := each * float64(i)
			out = append(out, leaves.Text{Words: a.Name, Y: y + nameDown, Px: namePx, Least: leastPx, Looks: leaves.Bold, Room: r.W})
			for k, v := range []float64{a.Before, a.After} {
				at, wide := y+under+deep*float64(k), (r.W-figures)*v/top
				fill, looks := leaves.Fill{Hue: leaves.White}, leaves.Plain
				if k == 1 {
					fill, looks = a.Fill, leaves.Bold
				}
				if wide > 0 {
					out = append(out, leaves.Box(0, at, wide, deep, fill, thinLine))
				}
				out = append(out, leaves.Text{Words: leaves.Num(v) + " g", X: wide + air, Y: at + deep/2 + down, Px: figurePx, Looks: looks})
			}
		}
		return out
	}
}

// Share is a part of a whole, in hundredths of it. Name is written on one that is plain and wide.
type Share struct {
	Of   float64
	Name string
	Fill leaves.Fill
}

// Stacked are shares side by side in one bar, each with its figure where there is room for it.
func Stacked(of []Share) leaves.Drawing {
	const figure, back, high, down = 110, 100, 50, 12
	const named, nameUp, nameDown = 220, 44, 68 // from how wide on; how far the figure rises and its name falls
	return func(r leaves.Room) (out []leaves.Mark) {
		at := 0.0
		for _, s := range of {
			wide := r.W * s.Of / hundredths
			if wide <= 0 {
				continue
			}
			out = append(out, leaves.Box(at, 0, wide, r.H, s.Fill, line))
			if wide > figure {
				mid, y := at+wide/2, r.H/2
				if s.Name != "" && wide > named {
					y -= nameUp
					out = append(out, leaves.Text{Words: s.Name, X: mid, Y: r.H/2 + nameDown, Px: figurePx, Anchor: leaves.Middle})
				}
				out = append(out, leaves.Box(mid-back/2, y-high/2, back, high, leaves.Fill{Hue: leaves.White}, 0),
					leaves.Text{Words: leaves.Digits(s.Of, 3), X: mid, Y: y + down, Px: figurePx, Looks: leaves.Bold, Anchor: leaves.Middle})
			}
			at += wide
		}
		return out
	}
}

// Hundred is a hundred squares, filled by shares that are rounded so that they come to a hundred.
func Hundred(of []Share) leaves.Drawing {
	const across, down, air = 20, 5, 3
	return func(r leaves.Room) (out []leaves.Mark) {
		side := math.Min(r.W/across, r.H/down)
		left, top := (r.W-across*side)/2, (r.H-down*side)/2
		sum, i := 0.0, 0
		for _, s := range of {
			sum += s.Of
			for ; i < int(math.Round(sum)) && i < across*down; i++ {
				out = append(out, leaves.Box(left+side*float64(i/down)+air, top+side*float64(i%down)+air, side-air-air, side-air-air, s.Fill, thinLine))
			}
		}
		return out
	}
}

// Mark is what happens between two temperatures.
type Mark struct {
	From, To float64
	Words    string
	Fill     leaves.Fill
}

// Ladder is a tall thermometer with °C to its left, °F to its right and beside that what happens where.
func Ladder(marks []Mark, cold, hot, each int, now float64) leaves.Drawing {
	const foot, head, half, inside, tick, words, down, least = 50, 40, 34, 20, 60, 72, 12, 8
	const middle, beside, wide, apart = .3, .58, 40, 56
	return func(r leaves.Room) (out []leaves.Mark) {
		at := func(c float64) float64 {
			return r.H - foot - (c-float64(cold))/float64(hot-cold)*(r.H-foot-head)
		}
		x := r.W * middle
		out = append(out, leaves.Box(x-half, down, half+half, r.H-foot+down, leaves.Fill{Hue: leaves.White}, line))
		filled := at(math.Min(math.Max(now, float64(cold)), float64(hot)))
		out = append(out, leaves.Box(x-inside, filled, inside+inside, r.H-foot+down/2-filled, leaves.Fill{Hue: leaves.Red}, 0))
		for c := cold; c <= hot; c += each {
			y := at(float64(c))
			out = append(out, leaves.Line(x-tick, y, x-half, y, line, ""), leaves.Line(x+half, y, x+tick, y, line, ""),
				leaves.Text{Words: strconv.Itoa(c) + " °C", X: x - words, Y: y + down, Px: figurePx, Anchor: leaves.End},
				leaves.Text{Words: leaves.Num(kitchen.Fahrenheit(float64(c))) + " °F", X: x + words, Y: y + down, Px: figurePx})
		}
		for _, m := range marks {
			low, high := at(m.From), at(m.To)
			out = append(out, leaves.Box(r.W*beside, high, wide, math.Max(low-high, least), m.Fill, thinLine),
				leaves.Text{Words: m.Words, X: r.W*beside + apart, Y: (low+high)/2 + down, Px: figurePx, Least: leastPx, Room: r.W*(1-beside) - apart})
		}
		return out
	}
}

// Scales is a pair of scales, the sign of the recipe scaler.
func Scales(r leaves.Room) (out []leaves.Mark) {
	const wide = 1.7
	s := math.Min(r.W/wide, r.H)
	x, y := r.W/2, (r.H-s)/2
	at := func(a, b float64) [2]float64 { return [2]float64{x + s*a, y + s*b} }
	bar := func(a, b, c, d float64) leaves.Mark {
		p, q := at(a, b), at(c, d)
		return leaves.Line(p[0], p[1], q[0], q[1], boldLine, "")
	}
	out = append(out, bar(0, .1, 0, .9), bar(-.55, .25, .55, .25), bar(-.28, .92, .28, .92))
	for _, k := range []float64{-.55, .55} {
		fill := leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
		if k > 0 {
			fill = leaves.Fill{Hue: leaves.Cyan, Pattern: "up"}
		}
		out = append(out, leaves.Poly{At: [][2]float64{at(k-.2, .6), at(k, .25), at(k+.2, .6)}, Edge: thinLine},
			leaves.Poly{At: [][2]float64{at(k-.24, .6), at(k+.24, .6), at(k+.14, .72), at(k-.14, .72)}, Fill: &fill, Edge: line})
	}
	return out
}

// Stack is a bar of shares half as high as its room, the sign of a mix.
func Stack(of ...Share) leaves.Drawing {
	const from, high = .3, .4
	return func(r leaves.Room) (out []leaves.Mark) {
		at := 0.0
		for _, s := range of {
			wide := r.W * s.Of / hundredths
			out = append(out, leaves.Box(at, r.H*from, wide, r.H*high, s.Fill, line))
			at += wide
		}
		return out
	}
}

// Thermometer is one, the sign of temperature.
func Thermometer(r leaves.Room) (out []leaves.Mark) {
	const bulb, ticks = .13, 5
	x, b := r.W/2, r.H*bulb
	red := leaves.Fill{Hue: leaves.Red}
	out = append(out, leaves.Box(x-b/2, line, b, r.H-b-b, leaves.Fill{Hue: leaves.White}, line), leaves.Box(x-b*.3, r.H*.4, b*.6, r.H*.45, red, 0),
		leaves.Disc{X: x, Y: r.H - b - thinLine, R: b, Fill: red, Edge: line})
	for i := range ticks {
		y := r.H * (.12 + bulb*float64(i))
		out = append(out, leaves.Line(x+b/2, y, x+b*1.1, y, line, ""))
	}
	return out
}

// Flask is one with something in it, the sign of science.
func Flask(r leaves.Room) []leaves.Mark {
	const glass = 8
	s := math.Min(r.W, r.H)
	foot := (r.H + s) / 2
	at := func(of ...[2]float64) [][2]float64 {
		for i, p := range of {
			of[i] = [2]float64{r.W/2 + s*p[0], foot - s*p[1]}
		}
		return of
	}
	return []leaves.Mark{
		leaves.Poly{At: at([2]float64{-.27, .31}, [2]float64{-.385, .07}, [2]float64{.385, .07}, [2]float64{.27, .31}), Fill: &leaves.Fill{Hue: leaves.Yellow, Pattern: "waves"}},
		leaves.Poly{At: at([2]float64{-.1, .95}, [2]float64{-.1, .6}, [2]float64{-.4, .05}, [2]float64{.4, .05}, [2]float64{.1, .6}, [2]float64{.1, .95}), Edge: glass},
	}
}

// Ticks are the moments between two years as red lines over a line with its first, middle and last year,
// for a tile.
func (h *History) Ticks(from, to int) leaves.Drawing {
	const foot, high, down, tick = .66, .42, 50, 14
	return func(r leaves.Room) (out []leaves.Mark) {
		at := func(year int) float64 { return float64(year-from) / float64(to-from) * r.W }
		base := r.H * foot
		for _, m := range h.moments {
			if m.Year >= from && m.Year <= to {
				out = append(out, leaves.Line(at(m.Year), base-r.H*high, at(m.Year), base, thinLine, leaves.Red))
			}
		}
		out = append(out, leaves.Line(0, base, r.W, base, line, ""))
		for i, year := range []int{from, (from + to) / 2, to} {
			x := at(year)
			out = append(out, leaves.Line(x, base, x, base+tick, line, ""),
				leaves.Text{Words: strconv.Itoa(year), X: x, Y: base + down, Px: leastPx, Anchor: []leaves.Anchor{leaves.Start, leaves.Middle, leaves.End}[i]})
		}
		return out
	}
}

// Beside are photographs side by side, for a tile: those of some IDs that there are.
func (p Pages) Beside(ids ...string) leaves.Drawing {
	var of []leaves.Picture
	for _, id := range ids {
		if one := p.Picture(id); one.Has() {
			of = append(of, one)
		}
	}
	return leaves.Beside(of...)
}
