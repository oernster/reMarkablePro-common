package leaves

import (
	"math"
	"strconv"
)

// The sizes of a chart's words and lines.
const (
	tickPx   = 32
	titlePx  = 34
	smallPx  = 30
	axisEdge = 5
	gridEdge = 2
	tickEdge = 4
)

// Axes are those of a chart: From and To are the ends of each, Ticks where a figure stands. The names
// tell what is along each, YName over the chart and XName under it. Say writes the figures; nil for Num.
type Axes struct {
	X, Y         [2]float64
	XTicks       []float64
	YTicks       []float64
	XName, YName string
	Left         float64 // the room for the figures of Y, 0 for the usual
	SayX, SayY   func(float64) string
}

// Chart is a chart being drawn.
type Chart struct {
	axes       Axes
	x, y, w, h float64 // the room between the axes
}

// At is where a pair of values stands.
func (c Chart) At(a, b float64) [2]float64 {
	return [2]float64{
		c.x + (a-c.axes.X[0])/(c.axes.X[1]-c.axes.X[0])*c.w,
		c.y + c.h - (b-c.axes.Y[0])/(c.axes.Y[1]-c.axes.Y[0])*c.h,
	}
}

// Line is a curve through values, drawn from one end of X to the other; values outside Y are left out.
func (c Chart) Line(steps int, value func(float64) float64) (out [][2]float64) {
	for i := range steps + 1 {
		x := c.axes.X[0] + (c.axes.X[1]-c.axes.X[0])*float64(i)/float64(steps)
		if y := value(x); y >= c.axes.Y[0] && y <= c.axes.Y[1] {
			out = append(out, c.At(x, y))
		}
	}
	return out
}

// Charted is a drawing of axes with what draw puts between them.
func Charted(of Axes, draw func(Chart, Room) []Mark) Drawing {
	const usualLeft, right, over, named, foot, footNamed = 96, 18, 12, 62, 52, 96
	const tick, tickDown, nameDown, figureDrop, figureOff = 12, 46, 88, 11, 12
	say := func(own func(float64) string) func(float64) string {
		if own == nil {
			return Num
		}
		return own
	}
	sayX, sayY := say(of.SayX), say(of.SayY)
	return func(r Room) (out []Mark) {
		left, top, under := of.Left, float64(over), float64(foot)
		if left == 0 {
			left = usualLeft
		}
		if of.YName != "" {
			top = named
			out = append(out, Text{Words: of.YName, X: 0, Y: tickPx, Px: titlePx, Least: smallPx, Looks: Bold, Room: r.W})
		}
		if of.XName != "" {
			under = footNamed
		}
		c := Chart{axes: of, x: left, y: top, w: r.W - left - right, h: r.H - top - under}
		base := c.y + c.h
		for _, v := range of.YTicks {
			y := c.At(of.X[0], v)[1]
			out = append(out, Line(c.x, y, c.x+c.w, y, gridEdge, Grey), Text{Words: sayY(v), X: c.x - figureOff, Y: y + figureDrop, Px: tickPx, Anchor: End, Least: smallPx, Room: left - figureOff})
		}
		for _, v := range of.XTicks {
			x := c.At(v, of.Y[0])[0]
			out = append(out, Line(x, base, x, base+tick, tickEdge, ""), Text{Words: sayX(v), X: x, Y: base + tickDown, Px: tickPx, Anchor: Middle})
		}
		out = append(out, Poly{At: [][2]float64{{c.x, c.y}, {c.x, base}, {c.x + c.w, base}}, Edge: axisEdge})
		if of.XName != "" {
			out = append(out, Text{Words: of.XName, X: c.x + c.w, Y: base + nameDown, Px: titlePx, Least: smallPx, Anchor: End, Room: r.W - right})
		}
		return append(out, draw(c, r)...)
	}
}

// Nice is a round value that holds v, with how many parts an axis up to it has.
func Nice(v float64) (top float64, parts int) {
	base := math.Pow(10, math.Floor(math.Log10(v)))
	const near = 1.0001 // v itself, however it was rounded
	for _, m := range []struct {
		by    float64
		parts int
	}{{1, 2}, {1.5, 3}, {2, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 3}, {8, 4}} {
		if v <= m.by*base*near {
			return m.by * base, m.parts
		}
	}
	return 10 * base, 5
}

// Ticks are the places of Nice's parts.
func Ticks(top float64, parts int) (out []float64) {
	for i := range parts + 1 {
		out = append(out, top*float64(i)/float64(parts))
	}
	return out
}

// Year is a value of one year; an estimate is hatched.
type Year struct {
	Year     int
	Value    float64
	Estimate bool
}

// Years is a bar for each year that has a value, over the years from one to another.
func Years(of []Year, hue string, from, to int, marked ...int) Drawing {
	const left, under, over, off, drop, tick, yearDown = 176, 46, 14, 12, 11, 10, 42
	const least, thin, edge, thick = .5, 14, .7, 1.5 // a narrow bar has a finer edge
	return func(r Room) (out []Mark) {
		most := 0.0
		for _, y := range of {
			most = math.Max(most, y.Value)
		}
		top, parts := Nice(most)
		base, each := r.H-under, (r.W-left)/float64(to-from+1)
		tall := base - over
		for i, v := range Ticks(top, parts) {
			y, ink, wide := base-tall*v/top, Grey, float64(gridEdge)
			if i == 0 {
				ink, wide = "", tickEdge
			}
			out = append(out, Line(left, y, r.W, y, wide, ink), Text{Words: Exact(v), X: left - off, Y: y + drop, Px: smallPx, Anchor: End, Room: left - off, Least: smallPx})
		}
		for _, y := range of {
			fill, wide, deep := Fill{Hue: hue}, edge, tall*y.Value/top
			if y.Estimate {
				fill = Fill{Hue: White, Pattern: "up"}
			}
			if each > thin {
				wide = thick
			}
			if deep > least {
				out = append(out, Box(left+each*float64(y.Year-from)+thick, base-deep, each-thick-thick, deep, fill, wide))
			}
		}
		for _, v := range append(append([]int{from}, marked...), to) {
			x, a := left+each*(float64(v-from)+.5), Middle
			if v == to {
				a = End
			}
			out = append(out, Line(x, base, x, base+tick, tickEdge, ""), Text{Words: strconv.Itoa(v), X: x, Y: base + yearDown, Px: smallPx, Anchor: a})
		}
		return out
	}
}
