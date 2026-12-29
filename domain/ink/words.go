package ink

import (
	"math"
	"slices"
)

// Fine is how many whole numbers a unit of the page is kept in.
const Fine = 10

// Words are what is in a box a few words go in: typed or written by hand in the
// units of the box, never both.
type Words struct {
	Typed   string
	Strokes []Stroke
}

// Empty reports whether nothing is there.
func (w Words) Empty() bool { return w.Typed == "" && len(w.Strokes) == 0 }

// Typing is w with words typed in place of anything written. Nothing typed leaves
// what was written.
func (w Words) Typing(words string) Words {
	if words != "" {
		w.Strokes = nil
	}
	w.Typed = words
	return w
}

// Written is w written by hand, in place of anything typed once there is ink.
func (w Words) Written(strokes []Stroke) Words {
	if len(strokes) > 0 {
		w.Typed = ""
	}
	w.Strokes = strokes
	return w
}

// Same reports whether two are the same words: the same typed or the same strokes, point by point.
func (w Words) Same(o Words) bool {
	return w.Typed == o.Typed && slices.EqualFunc(w.Strokes, o.Strokes, func(a, b Stroke) bool {
		return a.Pen == b.Pen && a.Hue == b.Hue && slices.Equal(a.Points, b.Points)
	})
}

// Settled are strokes as a file gives them back: what was written is the same to the last point before it is
// kept and after.
func Settled(strokes []Stroke) (out []Stroke) {
	to := func(v float64) float64 { return math.Round(v*Fine) / Fine }
	for _, s := range strokes {
		points := make([]Point, len(s.Points))
		for i, p := range s.Points {
			points[i] = Point{X: to(p.X), Y: to(p.Y), W: to(p.W)}
		}
		out = append(out, Drawn(s.Pen, s.Hue, points))
	}
	return out
}
