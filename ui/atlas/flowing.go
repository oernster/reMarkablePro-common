package atlas

import (
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Pointed draws a line with a head at its end.
func Pointed(c canvas.Canvas, a, b [2]float64, width, head float64, col color.Color) {
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	cos, sin := (b[0]-a[0])/long, (b[1]-a[1])/long
	x, y := b[0]-head*cos, b[1]-head*sin
	c.Line(a[0], a[1], x, y, width, col)
	c.Polygon([][2]float64{b, {x - head/2*sin, y + head/2*cos}, {x + head/2*sin, y - head/2*cos}}, col)
}

// Arc is a part of a circle from one angle to another, in degrees with the page's down.
func Arc(x, y, r, from, to float64) (out [][2]float64) {
	const steps = 24
	for i := range steps + 1 {
		sin, cos := math.Sincos((from + (to-from)*float64(i)/steps) * math.Pi / 180)
		out = append(out, [2]float64{x + r*cos, y + r*sin})
	}
	return out
}

// Flowing is what runs in a channel: Lines of flow, to the left where Way is less than 0 and none
// where it is 0, with the colour of the liquid and that of the lines.
type Flowing struct {
	Lines, Way      int
	Liquid, Strokes color.Color
}

// ChannelWall is how thick the wall of a channel so high is drawn.
func ChannelWall(r image.Rectangle) float64 {
	const least, part = 16, .09
	return max(least, float64(r.Dy())*part)
}

// Channel draws one cut along its length. Each line of flow is as long as the liquid is fast there.
func (s *Sheet) Channel(r image.Rectangle, of Flowing) {
	const begins, fastest, edges, edge, width, head = .3, .5, 40, 4, 6, 22
	wall := ChannelWall(r)
	s.Fill(r, of.Liquid)
	for _, y := range []int{r.Min.Y, r.Max.Y - int(wall)} {
		s.Panel(image.Rect(r.Min.X, y, r.Max.X, y+int(wall)), 0, edge, theme.Grey, theme.Black)
	}
	if of.Way == 0 {
		return
	}
	x, long := float64(r.Min.X)+float64(r.Dx())*begins, float64(r.Dx())*fastest
	if of.Way < 0 {
		x, long = float64(r.Max.X)-float64(r.Dx())*begins, -long
	}
	half, mid := float64(r.Dy())/2-wall, float64(r.Min.Y+r.Max.Y)/2
	to := func(k float64) [2]float64 { return [2]float64{x + long*(1-k*k), mid + k*half} }
	var front [][2]float64
	for i := range edges + 1 {
		front = append(front, to(-1+2*float64(i)/edges))
	}
	screens.Strokes(s.Canvas, of.Strokes, width, front, [][2]float64{{x, mid - half}, {x, mid + half}})
	for i := range of.Lines {
		k := -1 + 2*float64(i+1)/float64(of.Lines+1)
		Pointed(s.Canvas, [2]float64{x, mid + k*half}, to(k), width, head, of.Strokes)
	}
}

// Crossings are where a level line crosses the edges of some rings, from the left.
func Crossings(rings [][][2]float64, y float64) (out []float64) {
	for _, ring := range rings {
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			if (a[1] > y) != (b[1] > y) {
				out = append(out, a[0]+(y-a[1])/(b[1]-a[1])*(b[0]-a[0]))
			}
		}
	}
	slices.Sort(out)
	return out
}
