package atlas

import (
	"math"
	"strings"

	"remarkablepro-common/domain/figures"
)

// Chart is a curve over two scales with some points on it, the reader's own the first where there
// is one of it.
type Chart struct {
	Title      string
	Across, Up Scale
	Curve      [][2]float64 // in the units of the scales, all of it within them
	Edge       Edge
	Points     []ChartPoint
}

// Edge is an upright line where a curve ends, with what it says; one with no words is not drawn.
type Edge struct {
	At    float64
	Words string
}

// ChartPoint is one with what stands beside it. Own says that it is the reader's.
type ChartPoint struct {
	At   [2]float64
	Says string
	Own  bool
}

// Scale runs From one value to another with a mark at some of them.
type Scale struct {
	From, To float64
	Marks    []Mark
}

// Mark is a place on a scale with what is written there.
type Mark struct {
	At    float64
	Label string
}

// ScaleOf is a scale of so many equal steps with a mark at each, a unit after it.
func ScaleOf(from, to float64, steps int, unit string) Scale {
	s := Scale{From: from, To: to}
	for i := range steps + 1 {
		at := from + (to-from)*float64(i)/float64(steps)
		s.Marks = append(s.Marks, Mark{At: at, Label: plain(at) + unit})
	}
	return s
}

// Reaching is the end of a scale of so many round steps that a value stands on; 1 where there is
// nothing to reach.
func Reaching(most float64, steps int) float64 {
	const ten, slack = 10, 1e-9
	n := float64(steps)
	if most <= 0 {
		return 1
	}
	power := math.Pow(ten, math.Floor(math.Log10(most/n)))
	for _, by := range []float64{1, 2, 2.5, 5} {
		if by*power*n >= most*(1-slack) {
			return by * power * n
		}
	}
	return ten * power * n
}

// mostDigits is the most a result shows.
const mostDigits = 5

// Result is what a sum gives in at most five digits, a half rounded up once from all of them,
// with no comma in it. One that is very small or large is written with a power of ten.
func Result(v float64) string {
	const all, least, most = 12, -4, 6 // the digits a sum is sure of; the powers written plainly
	d := figures.Near(v, all).Round(mostDigits)
	if p := d.Power(); v != 0 && (p < least || p > most) {
		return plain(d.Shift(-p).Float()) + " × " + Ten(p)
	}
	return plain(d.Float())
}

// Ten is ten to a power.
func Ten(power int) string {
	return "10" + figures.Raise(figures.Decimal{Digits: int64(power)}.String())
}

// plain is a number with no comma between its thousands.
func plain(v float64) string {
	return strings.ReplaceAll(figures.Plain(v, mostDigits).String(), ",", "")
}
