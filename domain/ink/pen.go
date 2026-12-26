package ink

import "math"

// Pen is what a stroke is drawn with.
type Pen int

// The pens, in the order they are offered.
const (
	Ballpoint Pen = iota
	Fineliner
	Marker
	Pencil
	Mechanical
	Paintbrush
	Calligraphy
	Highlighter
	Shader
	Pens // the number of them
)

// Beneath reports whether a pen's ink lies under all other ink.
func (p Pen) Beneath() bool { return p == Highlighter }

// Thickness is one of three.
type Thickness int

const (
	Thin Thickness = iota
	Medium
	Thick
	Thicknesses
)

// times is how a thickness changes a pen's width.
var times = [Thicknesses]float64{Thin: 0.6, Medium: 1, Thick: 1.8}

// shape is how a pen's width answers the hand: its width pressed lightest and
// hardest; how much wider it is lying flat; whether its direction matters.
type shape struct {
	light, hard float64
	flat        float64
	slants      bool
}

var shapes = [Pens]shape{
	Ballpoint:   {light: 3, hard: 7},
	Fineliner:   {light: 5, hard: 5},
	Marker:      {light: 12, hard: 18},
	Pencil:      {light: 4, hard: 8, flat: 5},
	Mechanical:  {light: 4, hard: 4},
	Paintbrush:  {light: 3, hard: 30},
	Calligraphy: {light: 14, hard: 14, slants: true},
	Highlighter: {light: 44, hard: 44},
	Shader:      {light: 40, hard: 40},
}

const (
	// held is how far a pen leans in ordinary writing, as a share of flat:
	// only leaning further widens a pencil (a hand's was 0.23, measured).
	held = 0.4
	// nibSlant is the angle of a calligraphy pen's edge; edge is its
	// thinnest line as a share of its widest.
	nibSlant = math.Pi / 4
	edge     = 0.2
)

// Width is how wide a pen draws with a pressure and a lean, each from 0 to 1,
// on its way from one point to the next.
func (p Pen) Width(t Thickness, pressure, lean float64, from, to Point) float64 {
	s := shapes[p]
	w := s.light + (s.hard-s.light)*pressure
	if over := (lean - held) / (1 - held); over > 0 {
		w *= 1 + s.flat*over
	}
	if s.slants {
		angle := math.Atan2(to.Y-from.Y, to.X-from.X)
		w *= edge + (1-edge)*math.Abs(math.Sin(angle+nibSlant))
	}
	return w * times[t]
}
