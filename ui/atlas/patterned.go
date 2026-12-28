package atlas

import (
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// A pattern is drawn on squares of the side PatternSquare, times how coarse it is to be;
// halfStripe is half the width of one of its lines.
const (
	PatternSquare = 20
	halfStripe    = 1.5
)

// striped says that v is on a line at one of the places on a side of a square.
func striped(v float64, at ...float64) bool {
	return slices.ContainsFunc(at, func(p float64) bool { return math.Abs(v-p) <= halfStripe })
}

// slanted is striped for lines that rise to the right, each by where it meets the side.
func slanted(x, y float64, at ...float64) bool {
	return slices.ContainsFunc(at, func(p float64) bool { return math.Abs(x+y-p) <= halfStripe*math.Sqrt2 })
}

func rising(x, y float64) bool  { return slanted(x, y, 0, PatternSquare, 2*PatternSquare) }
func falling(x, y float64) bool { return rising(PatternSquare-x, y) }

// patternMarks say where the ink of each pattern is on a square.
var patternMarks = map[cutaway.Pattern]func(x, y float64) bool{
	"up":      rising,
	"down":    falling,
	"cross":   func(x, y float64) bool { return rising(x, y) || falling(x, y) },
	"level":   func(_, y float64) bool { return striped(y, 5, 15) },
	"upright": func(x, _ float64) bool { return striped(x, 5, 15) },
	"grid":    func(x, y float64) bool { return striped(x, 10) || striped(y, 10) },
	"dots":    func(x, y float64) bool { return math.Hypot(x-5, y-5) <= 2.6 || math.Hypot(x-15, y-15) <= 2.6 },
	"dashes":  func(x, y float64) bool { return striped(y, 5) && x <= 11 || striped(y, 15) && x >= 10 },
	"waves":   func(x, y float64) bool { return striped(y, 10-3.5*math.Sin(x*math.Pi/10)) },
	"wide_up": func(x, y float64) bool { return rising(x, y) || slanted(x, y, 8, 32) },
	"checks":  func(x, y float64) bool { return (x < 10) == (y < 10) },
}

// Inked says where on the page a pattern so coarse has its ink; nil for one with none.
func Inked(of cutaway.Pattern, grain float64) func(x, y float64) bool {
	mark, side := patternMarks[of], PatternSquare*grain
	if mark == nil {
		return nil
	}
	return func(x, y float64) bool { return mark(math.Mod(x, side)/grain, math.Mod(y, side)/grain) }
}

// Patterned is what a surface of a colour has at each place of the page: the colour with its
// pattern in whichever of black and white reads best on it. grain is how coarse it is, 1 on a page
// of its own.
func Patterned(ground color.RGBA, of cutaway.Pattern, grain float64) func(x, y float64) color.RGBA {
	inked, line := Inked(of, grain), theme.On(ground)
	return func(x, y float64) color.RGBA {
		if inked != nil && inked(x, y) {
			return line
		}
		return ground
	}
}

// Closed is a line that comes back to where it starts.
func Closed(of [][2]float64) [][2]float64 { return append(of[:len(of):len(of)], of[0]) }

// Shaped fills a shape but for its holes and draws a line round it and round them. at says where a
// place of the shape stands on the page.
func Shaped(c canvas.Canvas, of outlines.Shape, at func(outlines.Point) [2]float64, fill func(x, y float64) color.RGBA, edge float64) {
	rings := [][][2]float64{ringed(of.Outline, at)}
	for _, h := range of.Holes {
		rings = append(rings, ringed(h, at))
	}
	Filled(c, rings, fill)
	for _, ring := range rings {
		screens.Strokes(c, theme.Black, edge, Closed(ring))
	}
}

// Filled fills what an odd number of some rings lie round.
func Filled(c canvas.Canvas, rings [][][2]float64, fill func(x, y float64) color.RGBA) {
	// A row of pixels has one level, so its crossings are looked for once.
	level, across := math.NaN(), []float64(nil)
	c.Paint(canvas.Bounds(rings[0]), func(x, y float64) (color.RGBA, bool) {
		if y != level {
			level, across = y, Crossings(rings, y)
		}
		left, _ := slices.BinarySearch(across, x)
		return fill(x, y), left%2 == 1
	})
}

// ringed are the points of an outline where they stand on the page.
func ringed(of []outlines.Point, at func(outlines.Point) [2]float64) (out [][2]float64) {
	for _, q := range of {
		out = append(out, at(q))
	}
	return out
}
