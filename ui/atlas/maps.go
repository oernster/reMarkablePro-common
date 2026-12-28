package atlas

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Widths of a map's lines: the borders of the whole world, those of a part of it and the
// frame round a map.
const (
	FarBorder  = 2
	NearBorder = 3
	MapEdge    = 4
)

// DrawnLand is a land in view.
type DrawnLand struct {
	*countries.Land
	shape plot.Shape
}

// Mapped draws a map in r, each land filled as fill says; it answers those in view.
func (s *Sheet) Mapped(r image.Rectangle, of atlas.MapChart, border float32, fill func(code string) color.RGBA) []DrawnLand {
	view := of.Box()
	var lands []DrawnLand
	for i := range of.Lands {
		if l := &of.Lands[i]; view.Meets(l.Box) {
			lands = append(lands, DrawnLand{Land: l})
		}
	}
	canvas.Together(len(lands), func(i int) { lands[i].shape = plot.Trace(of.Rings, lands[i].Rings, of.Frame, r.Min) })
	bands := plot.Bands(s.Img, r)
	canvas.Together(len(bands), func(i int) {
		b := bands[i]
		for _, l := range lands {
			b.Fill(l.shape, fill(l.Code), image.Rectangle{})
			b.Outline(l.shape, border)
		}
		b.Paint(theme.Black)
	})
	s.Outline(r, MapEdge, theme.Black)
	return lands
}

// Encircled draws the border of the largest piece of a land as a thick line.
func (s *Sheet) Encircled(r image.Rectangle, of DrawnLand) {
	const thick = 10
	var main plot.Line
	most := 0
	for _, l := range of.shape {
		if b := l.Box(); b.Dx()*b.Dy() > most {
			main, most = l, b.Dx()*b.Dy()
		}
	}
	bands := plot.Bands(s.Img, r)
	canvas.Together(len(bands), func(i int) {
		bands[i].Outline(plot.Shape{main}, thick)
		bands[i].Paint(theme.Black)
	})
	s.Outline(r, MapEdge, theme.Black)
}

// LeastNumbered is how wide a country is to have a number where most of the countries have one.
const LeastNumbered = 36

// MapNumbers writes each number on its country, the most first, where that is at least so wide
// and there is room for it clear of the others and of what is taken. It answers the codes of
// the countries in view that have none written.
func (s *Sheet) MapNumbers(r image.Rectangle, of atlas.MapChart, lands []DrawnLand, least int, taken ...image.Rectangle) (left []string) {
	_, left = s.numbersOn(r, of, lands, least, taken)
	return left
}

// numbersOn is that with what the numbers take of the map.
func (s *Sheet) numbersOn(r image.Rectangle, of atlas.MapChart, lands []DrawnLand, least int, taken []image.Rectangle) (n *plot.Names, left []string) {
	const px, inside = KeyPx, 6
	lands = slices.DeleteFunc(slices.Clone(lands), func(l DrawnLand) bool { return of.Counts[l.Code] == 0 })
	slices.SortStableFunc(lands, func(a, b DrawnLand) int { return cmp.Compare(of.Counts[b.Code], of.Counts[a.Code]) })
	n = &plot.Names{Canvas: s.Canvas, Room: r.Inset(inside), Sizes: []int{px}, Taken: taken}
	at := make([]plot.Run, len(lands))
	canvas.Together(len(lands), func(i int) { at[i] = lands[i].shape.Middle(r.Inset(inside)) })
	for i, l := range lands {
		if !numbered(n, l.shape, at[i], strconv.Itoa(of.Counts[l.Code]), least) {
			left = append(left, l.Code)
		}
	}
	return n, left
}

// NumberEvery writes each number as MapNumbers does; one with no room on its country stands near
// it, a line leading there. It answers the codes of those with none even so.
func (s *Sheet) NumberEvery(r image.Rectangle, of atlas.MapChart, lands []DrawnLand) (left []string) {
	const however = 1 // narrow
	n, beside := s.numbersOn(r, of, lands, however, nil)
	for _, code := range beside {
		i := slices.IndexFunc(lands, func(l DrawnLand) bool { return l.Code == code })
		if !s.numberBeside(n, lands[i].shape.Middle(r), strconv.Itoa(of.Counts[code])) {
			left = append(left, code)
		}
	}
	return left
}

// slants are the ways a number may stand from its country: never level with it, where the line
// would read as a minus.
var slants = []float64{math.Pi / 4, 3 * math.Pi / 4, -math.Pi / 4, -3 * math.Pi / 4, math.Pi / 2, -math.Pi / 2}

// numberBeside writes a number as near the middle of its country as there is room; it answers
// whether there was any.
func (s *Sheet) numberBeside(n *plot.Names, at plot.Run, number string) bool {
	const (
		nearest, furthest, step = 40, 160, 8
		line                    = 4
		clear                   = 14  // of the number, where its line ends
		ample                   = 200 // the room it has across
	)
	if at.Width() == 0 {
		return false
	}
	x, y, before := (at.From+at.To)/2, at.Y, len(n.Taken)
	for far := nearest; far <= furthest; far += step {
		for _, way := range slants {
			dy, dx := math.Sincos(way)
			to := image.Pt(x+int(dx*float64(far)), y+int(dy*float64(far)))
			n.Write(number, plot.Run{From: to.X - ample/2, To: to.X + ample/2, Y: to.Y})
			if len(n.Taken) > before {
				short := float64(far - clear)
				s.Line(float64(x), float64(y), float64(x)+dx*short, float64(y)+dy*short, line, theme.Black)
				return true
			}
		}
	}
	return false
}

// numbered writes a country's number on its middle; where another stands there, on the middle
// of what is left of the country to one side of that. It answers whether there was room.
func numbered(n *plot.Names, of plot.Shape, at plot.Run, number string, least int) bool {
	before := len(n.Taken)
	write := func(at plot.Run) bool {
		if at.Width() >= least {
			n.Write(number, at)
		}
		return len(n.Taken) > before
	}
	if write(at) {
		return true
	}
	middle := image.Pt((at.From+at.To)/2, at.Y)
	for _, t := range n.Taken[:before] {
		if !middle.In(t.Inset(-KeyPx)) {
			continue
		}
		below, above, right, left := n.Room, n.Room, n.Room, n.Room
		below.Min.Y, above.Max.Y, right.Min.X, left.Max.X = t.Max.Y, t.Min.Y, t.Max.X, t.Min.X
		for _, room := range []image.Rectangle{below, above, right, left} {
			if write(of.Middle(room)) {
				return true
			}
		}
	}
	return false
}

// Part draws the line round a part of a map with its label over it; it answers what they take
// of the map.
func (s *Sheet) Part(r image.Rectangle, of atlas.MapChart, p atlas.MapPart) []image.Rectangle {
	const wide, up, px, inside = 4, 14, KeyPx, 4
	west, north := of.Pixel(p.NorthWest)
	east, south := of.Pixel(p.SouthEast)
	box := image.Rect(int(west), int(north), int(east), int(south)).Add(r.Min).Intersect(r.Inset(inside))
	x0, y0, x1, y1 := float64(box.Min.X), float64(box.Min.Y), float64(box.Max.X), float64(box.Max.Y)
	s.Dashed([][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}, wide, screens.Dashes{On: 14, Off: 10}, theme.Black)
	if p.Label == "" {
		return []image.Rectangle{box}
	}
	at := image.Pt((box.Min.X+box.Max.X)/2, box.Min.Y-up)
	s.Haloed(p.Label, at, px, canvas.SansBold, canvas.Middle)
	half := s.WidthOf(p.Label, px, canvas.SansBold) / 2
	return []image.Rectangle{box, image.Rect(at.X-half, at.Y-px, at.X+half, at.Y)}
}

// TintKey says on a line no longer than room what the colours of the countries stand for.
func (s *Sheet) TintKey(of theme.Tints, x, baseline, room int) {
	const w, h, up, edge, toWords, widest, px = 54, 42, 34, 3, 70, 40, 36
	spare := room
	for _, t := range of {
		spare -= toWords + s.WidthOf(t.Words, px, canvas.Sans)
	}
	apart := min(widest, spare/max(1, len(of)-1))
	if apart <= 0 {
		s.Cut = append(s.Cut, "the key of the map")
	}
	for _, t := range of {
		s.Panel(screens.Rect(x, baseline-up, w, h), 0, edge, t.Col, theme.Black)
		x = s.Label(t.Words, image.Pt(x+toWords, baseline), s.g.Width, px, canvas.Sans, canvas.Start) + apart
	}
}
