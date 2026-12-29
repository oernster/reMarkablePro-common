package compendium

import (
	"math"

	"remarkablepro-common/application/leaves"
)

// curved is how many straight pieces a curve is drawn in.
const curved = 16

// Curve is points along an outline: a part of four points is a curve that leaves the first towards the second and
// comes to the fourth from the third; any other part is taken as it is.
func Curve(parts ...[][2]float64) (out [][2]float64) {
	const ends = 4
	for _, p := range parts {
		if len(p) != ends {
			out = append(out, p...)
			continue
		}
		for i := range curved + 1 {
			t := float64(i) / curved
			u := 1 - t
			var at [2]float64
			for k := range at {
				at[k] = u*u*u*p[0][k] + 3*u*u*t*p[1][k] + 3*u*t*t*p[2][k] + t*t*t*p[3][k]
			}
			out = append(out, at)
		}
	}
	return out
}

// Oval is points along an ellipse about a place, from one angle to another in degrees; 0 is to the right and 90 down.
func Oval(x, y, across, down, from, to float64) (out [][2]float64) {
	const pieces, half = 40, 180
	for i := range pieces + 1 {
		a := (from + (to-from)*float64(i)/pieces) * math.Pi / half
		out = append(out, [2]float64{x + across*math.Cos(a), y + down*math.Sin(a)})
	}
	return out
}

// Area is a closed shape with a fill and a line round it.
func Area(at [][2]float64, fill leaves.Fill, edge float64) leaves.Poly {
	return leaves.Poly{At: at, Fill: &fill, Edge: edge}
}

// Pipe is a line of a hue with a black line along both its sides.
func Pipe(at [][2]float64, hue string, wide float64) []leaves.Mark {
	const rim = 6
	return []leaves.Mark{leaves.Poly{At: at, Edge: wide + rim}, leaves.Poly{At: at, Edge: wide, Ink: hue}}
}

// Arrow is a black line through some points that ends in a head.
func Arrow(at [][2]float64, wide float64) []leaves.Mark {
	const head, half = 2.8, .5
	n := len(at)
	a, b := at[n-2], at[n-1]
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	if long == 0 {
		return nil
	}
	dx, dy, size := (b[0]-a[0])/long, (b[1]-a[1])/long, wide*head
	foot := [2]float64{b[0] - dx*size, b[1] - dy*size}
	line := append(append([][2]float64(nil), at[:n-1]...), foot)
	return []leaves.Mark{
		leaves.Poly{At: line, Edge: wide},
		Area([][2]float64{b, {foot[0] - dy*size*half, foot[1] + dx*size*half}, {foot[0] + dy*size*half, foot[1] - dx*size*half}}, leaves.Fill{Hue: leaves.Black}, 1),
	}
}

// Lying is a value as a bar that lies, with its name before it and its figure behind it. One with no fill of its own
// has that of its Bars.
type Lying struct {
	Name, Said string
	Value      float64
	Fill       *leaves.Fill
	Act        leaves.Act
}

// Bars are bars that lie on one scale: how much room their names and their figures take, what a whole bar stands
// for and how deep the row of each is at the least and at the most.
type Bars struct {
	Left, Right, Top float64
	Fill             leaves.Fill
	Low, Most        int
	Weight           float64
}

// Of are some values as bars, one under another.
func (o Bars) Of(of []Lying) leaves.Draw {
	const gap, px, least, drop, edge, deepest = 12, 36, 30, 13, 4, 60
	return leaves.Draw{Low: o.Low * len(of), Most: o.Most * len(of), Weight: o.Weight, What: func(r leaves.Room) (out []leaves.Mark) {
		each, wide := r.H/float64(len(of)), r.W-o.Left-o.Right
		for i, v := range of {
			y, deep, long := each*float64(i), min(each-gap, deepest), wide*v.Value/o.Top
			mid, fill := y+each/2, o.Fill
			if v.Fill != nil {
				fill = *v.Fill
			}
			x := o.Left + long + gap
			out = append(out,
				leaves.Text{Words: v.Name, Y: mid + drop, Px: px, Looks: leaves.Bold, Room: o.Left - gap, Least: least},
				leaves.Box(o.Left, mid-deep/2, long, deep, fill, edge),
				leaves.Text{Words: v.Said, X: x, Y: mid + drop, Px: px, Room: r.W - x, Least: least})
			if v.Act.Does() {
				out = append(out, leaves.Tap{Y: y, W: r.W, H: each, Act: v.Act})
			}
		}
		return out
	}}
}
