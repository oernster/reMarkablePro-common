package atlas

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// CutLine is how a style of a cutaway's lines is drawn: how wide, how wide the paler line under it
// is, where there is one, its dashes and whether it swings on a straight way. Still says that it ends
// in no arrow, whatever its style. A stream has a Core of its colour in the black line, with a thinner
// Thread along it in the dashes.
type CutLine struct {
	Width, Casing float64
	Dashes        screens.Dashes
	Waves, Still  bool
	Core, Thread  float64
}

// CutLines are the styles by their names.
type CutLines map[cutaway.Style]CutLine

// Along is the way from a to b: its direction and how long it is.
func Along(a, b [2]float64) (cos, sin, long float64) {
	long = math.Hypot(b[0]-a[0], b[1]-a[1])
	return (b[0] - a[0]) / long, (b[1] - a[1]) / long, long
}

// Tipped is the head of an arrow whose point is at b, so long and broad times that to each side;
// base is where its line ends.
func Tipped(a, b [2]float64, long, broad float64) (head [][2]float64, base [2]float64) {
	cos, sin, _ := Along(a, b)
	base = [2]float64{b[0] - long*cos, b[1] - long*sin}
	return [][2]float64{b, {base[0] - long*broad*sin, base[1] + long*broad*cos}, {base[0] + long*broad*sin, base[1] - long*broad*cos}}, base
}

// Waving is the way from a to b as a wave of so many turns that swings so far to each side.
func Waving(a, b [2]float64, swing float64, turns int) (out [][2]float64) {
	const each = 14 // points to a turn
	cos, sin, long := Along(a, b)
	for i := range turns*each + 1 {
		gone := float64(i) / float64(turns*each)
		off := swing * math.Sin(2*math.Pi*float64(turns)*gone)
		out = append(out, [2]float64{a[0] + cos*long*gone - sin*off, a[1] + sin*long*gone + cos*off})
	}
	return out
}

// Cutaway draws a stage of a cutaway in the middle of r as large as fits, with no words: its
// surfaces, then its lines in the styles by. grain is how coarse the patterns and how thick the
// lines are, 1 on a page of its own. It answers where a place of the drawing stands on the page.
func (s *Sheet) Cutaway(of *cutaway.Stage, r image.Rectangle, grain float64, by CutLines) func(outlines.Point) [2]float64 {
	return s.CutawayIn(of, r, grain, by, func(v cutaway.Surface) func(x, y float64) color.RGBA {
		return Patterned(theme.Named(v.Colour), v.Pattern, grain)
	})
}

// CutawayIn is that for an app with patterns of its own: fill is what a surface has at each place of
// the page.
func (s *Sheet) CutawayIn(of *cutaway.Stage, r image.Rectangle, grain float64, by CutLines, fill func(cutaway.Surface) func(x, y float64) color.RGBA) func(outlines.Point) [2]float64 {
	const edge = 4
	box := of.Box()
	wide, tall := box[2]-box[0], box[3]-box[1]
	k := math.Min(float64(r.Dx())/wide, float64(r.Dy())/tall)
	left, top := float64(r.Min.X)+(float64(r.Dx())-wide*k)/2, float64(r.Min.Y)+(float64(r.Dy())-tall*k)/2
	at := func(q outlines.Point) [2]float64 {
		return [2]float64{left + (q[0]-box[0])*k, top + (q[1]-box[1])*k}
	}
	for _, v := range of.Surfaces {
		inside := fill(v)
		for _, g := range v.Shapes {
			Shaped(s.Canvas, g, at, inside, edge*grain)
		}
	}
	for _, l := range of.Lines {
		by[l.Style].draw(s.Canvas, ringed(l.Points, at), theme.Named(l.Colour), l.Style.Moves(), grain)
	}
	return at
}

// Draw draws a line along some points in a style. One that moves ends in an arrow.
func (by CutLines) Draw(c canvas.Canvas, style cutaway.Style, along [][2]float64, col color.RGBA, grain float64) {
	by[style].draw(c, along, col, style.Moves(), grain)
}

func (as CutLine) draw(c canvas.Canvas, of [][2]float64, col color.RGBA, moves bool, grain float64) {
	const (
		head, most, broad, headEdge = 24, .6, .5, 2
		swing, turn                 = 7, 34
	)
	line := func(of [][2]float64, width float64, col color.Color, d screens.Dashes) {
		if d.On == 0 {
			screens.Strokes(c, col, width*grain, of)
			return
		}
		screens.Dashed(c, of, width*grain, screens.Dashes{On: d.On * grain, Off: d.Off * grain}, col)
	}
	if as.Core > 0 {
		thread := theme.White
		if col != theme.Black {
			thread = theme.Blue
		}
		line(of, as.Width, theme.Black, screens.Dashes{})
		line(of, as.Core, col, screens.Dashes{})
		line(of, as.Thread, thread, as.Dashes)
		return
	}
	if !moves || as.Still {
		if as.Casing > 0 {
			line(of, as.Casing, theme.White, screens.Dashes{})
		}
		line(of, as.Width, col, as.Dashes)
		return
	}
	under := theme.White
	if col == theme.White {
		under = theme.Black
	}
	last, tip := of[len(of)-2], of[len(of)-1]
	_, _, long := Along(last, tip)
	shape, base := Tipped(last, tip, math.Min(head*grain, long*most), broad)
	body := append(of[:len(of)-1:len(of)-1], base)
	if as.Waves && len(of) == 2 {
		_, _, long = Along(last, base)
		body = Waving(last, base, swing*grain, max(1, int(math.Round(long/(turn*grain)))))
	}
	line(body, as.Casing, under, screens.Dashes{})
	line(body, as.Width, col, as.Dashes)
	c.Polygon(shape, col)
	screens.Strokes(c, under, headEdge*grain, Closed(shape))
}
