package leaf

import (
	"image"
	"image/color"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// marks draws a drawing in its room.
func (s *setter) marks(of leaves.Drawing, x, y, w, h float64) {
	for _, m := range of(leaves.Room{W: w, H: h, Width: s.width}) {
		s.mark(m, x, y)
	}
}

func (s *setter) mark(m leaves.Mark, x, y float64) {
	switch m := m.(type) {
	case leaves.Poly:
		s.poly(m, x, y)
	case leaves.Disc:
		s.disc(m, x, y)
	case leaves.Text:
		s.text(m, x, y)
	case leaves.Photo:
		s.Photographs(s.p.photographs, max(m.W, m.H) <= SmallSide, false, atlas.Shown{Key: m.Picture.Key, Held: true, Box: inBox(m.Picture, rectOf(x+m.X, y+m.Y, m.W, m.H))})
	case leaves.Hand:
		s.hand(m.Strokes, x+m.X, y+m.Y, m.W, m.H, m.Most, m.Middled)
	case leaves.Tap:
		s.does(rectOf(x+m.X, y+m.Y, m.W, m.H), m.Act)
	case leaves.Lands:
		s.lands(m, x, y)
	}
}

// inked is the colour of a line: black unless it says another.
func inked(name string) color.RGBA {
	if name == "" {
		return theme.Black
	}
	return theme.Named(name)
}

// box is a rectangle with a line round it.
func (s *setter) box(x, y, w, h float64, fill leaves.Fill, edge float64) {
	s.poly(leaves.Box(0, 0, w, h, fill, edge), x, y)
}

func (s *setter) poly(m leaves.Poly, x, y float64) {
	at := make([][2]float64, len(m.At))
	for i, p := range m.At {
		at[i] = [2]float64{p[0] + x, p[1] + y}
	}
	ink := inked(m.Ink)
	if m.Fill != nil {
		if r, upright := boxOf(at); upright { // most of what is drawn; far quicker than a shape
			s.filled(r, *m.Fill)
			if m.Edge > 0 {
				s.Outline(r, max(1, whole(m.Edge)), ink)
			}
			return
		}
		s.shaped(at, *m.Fill)
		at = atlas.Closed(at)
	}
	switch {
	case m.Edge == 0:
	case m.Dash[0] > 0:
		screens.Dashed(s.Canvas, at, m.Edge, screens.Dashes{On: m.Dash[0], Off: m.Dash[1]}, ink)
	default:
		screens.Strokes(s.Canvas, ink, m.Edge, at)
	}
}

// boxOf is the rectangle that four corners in turn make.
func boxOf(at [][2]float64) (r image.Rectangle, upright bool) {
	if len(at) != 4 || at[0][1] != at[1][1] || at[1][0] != at[2][0] || at[2][1] != at[3][1] || at[3][0] != at[0][0] {
		return r, false
	}
	return rectOf(at[0][0], at[0][1], at[2][0]-at[0][0], at[2][1]-at[0][1]), true
}

// inkOn is what the pattern of a fill is drawn in: whichever of black and white reads best on its hue;
// white for level lines on cyan, which black ones would turn into another colour.
func inkOn(fill leaves.Fill) color.RGBA {
	if fill.Hue == leaves.Cyan && fill.Pattern == "level" {
		return theme.White
	}
	return theme.On(theme.Named(fill.Hue))
}

func patterned(fill leaves.Fill) func(x, y float64) color.RGBA {
	has, ground, ink := atlas.Inked(fill.Pattern, 1), theme.Named(fill.Hue), inkOn(fill)
	return func(x, y float64) color.RGBA {
		if has != nil && has(x, y) {
			return ink
		}
		return ground
	}
}

func (s *setter) filled(r image.Rectangle, fill leaves.Fill) {
	ground := theme.Named(fill.Hue)
	if fill.Pattern == "" {
		s.Fill(r, ground)
		return
	}
	at := patterned(fill)
	s.Paint(r, func(x, y float64) (color.RGBA, bool) { return at(x, y), true })
}

func (s *setter) shaped(at [][2]float64, fill leaves.Fill) {
	ground := theme.Named(fill.Hue)
	if fill.Pattern == "" {
		s.Polygon(at, ground)
		return
	}
	atlas.Filled(s.Canvas, [][][2]float64{at}, patterned(fill))
}

func (s *setter) disc(m leaves.Disc, x, y float64) {
	const corners = 48
	x, y = x+m.X, y+m.Y
	if m.Fill.Pattern == "" {
		s.Disc(x, y, m.R, theme.Named(m.Fill.Hue))
	} else {
		at := make([][2]float64, corners)
		for i := range at {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / corners)
			at[i] = [2]float64{x + m.R*cos, y + m.R*sin}
		}
		s.shaped(at, m.Fill)
	}
	if m.Edge > 0 {
		s.Ring(x, y, m.R+m.Edge/2, m.Edge, theme.Black)
	}
}

func (s *setter) text(m leaves.Text, x, y float64) {
	room, least := m.Room, m.Least
	if room == 0 {
		room = math.Inf(1)
	}
	if least == 0 {
		least = m.Px
	}
	if m.Cut {
		m.Words, m.Px = s.short(m.Words, room, m.Px, m.Looks)
	}
	px := m.Px
	for px > least && s.width(m.Words, px, m.Looks) > room {
		px--
	}
	if m.Up {
		if s.width(m.Words, px, m.Looks) > room {
			s.Cut = append(s.Cut, m.Words)
		}
		s.Upward(m.Words, whole(x+m.X), whole(y+m.Y), px, styles[m.Looks], inked(m.Ink))
		return
	}
	if m.Halo {
		s.Haloed(m.Words, image.Pt(whole(x+m.X), whole(y+m.Y)), px, styles[m.Looks], anchors[m.Anchor])
		return
	}
	s.say(m.Words, x+m.X, y+m.Y, room, px, m.Looks, m.Anchor, inked(m.Ink))
}

// lands draws a map; what a tap on it does is asked of the country that is there.
func (s *setter) lands(m leaves.Lands, x, y float64) {
	r := rectOf(x+m.X, y+m.Y, m.W, m.H)
	view := m.View
	if view == (geography.View{}) {
		view = m.Extent.Whole()
	}
	chart := worded.MapChart{Frame: m.Extent.On(view, r.Dx(), r.Dy()), Outlines: m.Of, Counts: map[string]int{}}
	for code := range m.Acts {
		chart.Counts[code] = 1
	}
	drawn := s.Mapped(r, chart, float32(m.Edge), func(code string) color.RGBA {
		if f, has := m.Fills[code]; has {
			return theme.Named(f.Hue)
		}
		return theme.White
	})
	for _, l := range drawn {
		if f := m.Fills[l.Code]; f.Pattern != "" {
			rings := make([][][2]float64, 0, len(l.Shape))
			for _, line := range l.Shape {
				ring := make([][2]float64, len(line))
				for i, d := range line {
					ring[i] = [2]float64{float64(d.X), float64(d.Y)}
				}
				rings = append(rings, ring)
			}
			s.overlaid(rings, r, f)
		}
	}
	if len(m.Acts) > 0 {
		s.answers(r, func(at image.Point) leaves.Act { return m.Acts[chart.Tapped(at.Sub(r.Min))] })
	}
}

// overlaid inks the pattern of a fill over what lies in some rings, within r.
func (s *setter) overlaid(rings [][][2]float64, r image.Rectangle, fill leaves.Fill) {
	has := atlas.Inked(fill.Pattern, 1)
	if has == nil {
		return
	}
	ink := inkOn(fill)
	level, across := math.NaN(), []float64(nil)
	for _, ring := range rings {
		if len(ring) == 0 {
			continue
		}
		s.Paint(boundsOf(ring).Intersect(r), func(x, y float64) (color.RGBA, bool) {
			if y != level {
				level, across = y, atlas.Crossings([][][2]float64{ring}, y)
			}
			left := 0
			for left < len(across) && across[left] <= x {
				left++
			}
			return ink, left%2 == 1 && has(x, y)
		})
		level = math.NaN()
	}
}

func boundsOf(ring [][2]float64) image.Rectangle {
	west, north, east, south := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range ring {
		west, north, east, south = math.Min(west, p[0]), math.Min(north, p[1]), math.Max(east, p[0]), math.Max(south, p[1])
	}
	return image.Rect(int(west), int(north), int(east)+1, int(south)+1)
}
