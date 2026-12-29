package leaves

import (
	"math"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/ink"
)

// Room is what a drawing has: its size in pixels and the width words take in the real font.
type Room struct {
	W, H  float64
	Width func(words string, px int, looks Looks) float64
}

// Drawing answers the marks that fill a room, in the order they are drawn. A mark's places are counted
// from the room's top left corner.
type Drawing func(Room) []Mark

// Mark is one thing drawn. Each kind is a struct of this file.
type Mark interface{ mark() }

// Anchor is which part of words stands at their place.
type Anchor int

const (
	Start Anchor = iota
	Middle
	End
)

type (
	// Poly is a line through points, else an area where it has a Fill, whose line closes. Edge is how
	// wide the line is, 0 for none; Ink its hue, black where it is empty. Dash is how long the dashes and
	// the gaps are; 0 for a whole line.
	Poly struct {
		At   [][2]float64
		Fill *Fill
		Edge float64
		Ink  string
		Dash [2]float64
	}

	// Disc is a circle with a line of Edge round it.
	Disc struct {
		X, Y, R float64
		Fill    Fill
		Edge    float64
	}

	// Text is one line of words on the baseline Y. Where it has a Room it is made smaller to fit, down to
	// Least. Halo is a white edge, for words that stand over lines. Cut is for words of the reader's, which may be
	// of any length: what still does not fit is left out behind three points. Up is for words that stand, read from
	// their foot up, with X at their baseline.
	Text struct {
		Words  string
		X, Y   float64
		Px     int
		Least  int
		Looks  Looks
		Anchor Anchor
		Room   float64
		Ink    string
		Halo   bool
		Cut    bool
		Up     bool
	}

	// Photo is a photograph, whole, in the middle of a box.
	Photo struct {
		Picture    Picture
		X, Y, W, H float64
	}

	// Hand is words written by hand, whole within a box and no larger than Most pixels to a unit of
	// theirs, from its left or in its middle.
	Hand struct {
		Strokes    []ink.Stroke
		X, Y, W, H float64
		Most       float64
		Middled    bool
	}

	// Tap makes a box answer.
	Tap struct {
		X, Y, W, H float64
		Act        Act
	}

	// Lands is a map of the countries in a box: those with a Fill have it, the others are white. A tap on
	// one with an Act does it. Edge is how wide the borders are.
	Lands struct {
		X, Y, W, H float64
		Extent     geography.Extent
		View       geography.View // the zero one is the whole extent
		Of         *countries.Outlines
		Fills      map[string]Fill
		Acts       map[string]Act
		Edge       float64
	}
)

func (Poly) mark()  {}
func (Disc) mark()  {}
func (Text) mark()  {}
func (Photo) mark() {}
func (Hand) mark()  {}
func (Tap) mark()   {}
func (Lands) mark() {}

// Box is a rectangle with a line of edge round it.
func Box(x, y, w, h float64, fill Fill, edge float64) Poly {
	return Poly{At: [][2]float64{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}, Fill: &fill, Edge: edge}
}

// Line is a line from one place to another.
func Line(x1, y1, x2, y2, wide float64, ink string) Poly {
	return Poly{At: [][2]float64{{x1, y1}, {x2, y2}}, Edge: wide, Ink: ink}
}

// Shape is what tells one series of a chart from another without its hue.
type Shape int

const (
	Round Shape = iota
	Square
	Up
	Down
	Diamond
	Crossed
)

// The size of a Dot and the lines it is drawn with.
const (
	dotEdge  = 4
	dotCross = 6
)

// Dot is a mark of a shape about a place, r from its middle to its edge.
func Dot(x, y float64, of Shape, hue string, r float64) []Mark {
	fill := Fill{Hue: hue}
	turned := func(at [][2]float64) []Mark {
		for i := range at {
			at[i] = [2]float64{x + r*at[i][0], y + r*at[i][1]}
		}
		return []Mark{Poly{At: at, Fill: &fill, Edge: dotEdge}}
	}
	switch of {
	case Square:
		return []Mark{Box(x-r, y-r, r+r, r+r, fill, dotEdge)}
	case Up:
		return turned([][2]float64{{0, -1.2}, {1.15, .9}, {-1.15, .9}})
	case Down:
		return turned([][2]float64{{0, 1.2}, {1.15, -.9}, {-1.15, -.9}})
	case Diamond:
		return turned([][2]float64{{0, -1.3}, {1.3, 0}, {0, 1.3}, {-1.3, 0}})
	case Crossed:
		return []Mark{Line(x-r, y-r, x+r, y+r, dotCross, ""), Line(x-r, y+r, x+r, y-r, dotCross, "")}
	}
	return []Mark{Disc{X: x, Y: y, R: r, Fill: fill, Edge: dotEdge}}
}

// Shifted are marks moved right and down.
func Shifted(of []Mark, x, y float64) []Mark {
	out := make([]Mark, 0, len(of))
	for _, m := range of {
		switch m := m.(type) {
		case Poly:
			at := make([][2]float64, len(m.At))
			for i, p := range m.At {
				at[i] = [2]float64{p[0] + x, p[1] + y}
			}
			m.At = at
			out = append(out, m)
		case Disc:
			m.X, m.Y = m.X+x, m.Y+y
			out = append(out, m)
		case Text:
			m.X, m.Y = m.X+x, m.Y+y
			out = append(out, m)
		case Photo:
			m.X, m.Y = m.X+x, m.Y+y
			out = append(out, m)
		case Hand:
			m.X, m.Y = m.X+x, m.Y+y
			out = append(out, m)
		case Tap:
			m.X, m.Y = m.X+x, m.Y+y
			out = append(out, m)
		case Lands:
			m.X, m.Y = m.X+x, m.Y+y
			out = append(out, m)
		}
	}
	return out
}

// Boxed is a drawing within a frame.
func Boxed(of Drawing) Drawing {
	const inside, edge = 14, 4
	return func(r Room) []Mark {
		within := r
		within.W, within.H = r.W-inside-inside, r.H-inside-inside
		return append([]Mark{Box(0, 0, r.W, r.H, Fill{Hue: White}, edge)}, Shifted(of(within), inside, inside)...)
	}
}

// Beside is some photographs in a row, all of one height.
func Beside(of ...Picture) Drawing {
	const gap = 12
	return func(r Room) (out []Mark) {
		wide := 0.0
		for _, p := range of {
			wide += float64(p.W) / float64(p.H)
		}
		gaps := gap * float64(len(of)-1)
		high := math.Min(r.H, (r.W-gaps)/wide)
		left := (r.W - gaps - high*wide) / 2
		for _, p := range of {
			w := high * float64(p.W) / float64(p.H)
			out = append(out, Photo{p, left, (r.H - high) / 2, w, high})
			left += w + gap
		}
		return out
	}
}
