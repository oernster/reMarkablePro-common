// Package cutaway is a schematic drawing of a thing cut open, stage by stage: surfaces told apart by
// a colour and a pattern, lines by a style and labels with a line to what each names.
package cutaway

import "remarkablepro-common/domain/outlines"

// Pattern is what tells a surface apart without its colour; Style how a line is drawn.
type (
	Pattern string
	Style   string
)

// Patterns are all that a surface may have.
var Patterns = []Pattern{"plain", "up", "down", "cross", "level", "upright", "grid", "dots", "dashes", "waves", "wide_up", "checks"}

// The styles of what stays where it is: a wire or an edge and a help line. An app names those of
// what goes on its way.
const (
	Wire Style = "wire"
	Thin Style = "thin"
)

// Moves says that a line of the style ends in an arrow.
func (s Style) Moves() bool { return s != Wire && s != Thin }

// Surface is a part as it is drawn at one stage. Its colour is six hexadecimal digits. Role is what
// it is in the key of an app that has one.
type Surface struct {
	Name, Role, Colour string
	Pattern            Pattern
	Shapes             []outlines.Shape
}

// Line goes along its points.
type Line struct {
	Name, Colour string
	Style        Style
	Points       []outlines.Point
}

// Label is what stands at one side of a drawing with a line to a place on it.
type Label struct {
	Words string
	Right bool
	To    outlines.Point
}

// Stage is one of the drawings of a thing: across to the right and down, in its own units. Frame is
// the room it is drawn in, left, top, right and foot, so that every stage of a thing has the same; all
// 0 for what it takes.
type Stage struct {
	Name     string
	Frame    [4]float64
	Surfaces []Surface
	Lines    []Line
	Labels   []Label
}

// Box is the frame, else the room that the surfaces and the lines take.
func (s Stage) Box() (box [4]float64) {
	if s.Frame != box {
		return s.Frame
	}
	first := true
	take := func(points []outlines.Point) {
		for _, p := range points {
			if first {
				box, first = [4]float64{p[0], p[1], p[0], p[1]}, false
			}
			box = [4]float64{min(box[0], p[0]), min(box[1], p[1]), max(box[2], p[0]), max(box[3], p[1])}
		}
	}
	for _, v := range s.Surfaces {
		for _, g := range v.Shapes {
			take(g.Outline)
		}
	}
	for _, l := range s.Lines {
		take(l.Points)
	}
	return box
}
