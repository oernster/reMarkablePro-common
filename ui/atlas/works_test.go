package atlas_test

import (
	"image"
	"testing"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// A drawing stands in the middle of its place with its heights upward; lying, its head is to the
// left. What is outside its box is not drawn, a hole shows what is behind and a part with no
// colour is its line alone.
func TestWorks(t *testing.T) {
	ring := func(left, foot, right, head float64) []outlines.Point {
		return []outlines.Point{{left, foot}, {right, foot}, {right, head}, {left, head}}
	}
	of := outlines.Works{Box: [4]float64{0, 0, 10, 20}, Stage: outlines.Stage{Parts: []outlines.Part{
		{Name: "foot", Colour: "ff0000", Shapes: []outlines.Shape{{Outline: ring(0, 0, 10, 10), Holes: [][]outlines.Point{ring(4, 4, 6, 6)}}}},
		{Name: "head", Colour: "0000ff", Shapes: []outlines.Shape{{Outline: ring(-30, 10, 40, 20)}}},
		{Name: "line", Shapes: []outlines.Shape{{Outline: ring(1, 1, 3, 3)}}},
	}}}
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		r := image.Rect(300, 300, 700, 700)
		for _, lying := range []bool{false, true} {
			s := p.Blank()
			at := s.Works(of, r, 2, lying)
			if at.Scale != 20 {
				f.Errorf("one unit takes %v", at.Scale)
			}
			for what, c := range map[string]struct {
				of   outlines.Point
				want any
			}{"the foot": {outlines.Point{8, 2}, theme.Red}, "the head": {outlines.Point{5, 15}, theme.Blue}, "its hole": {outlines.Point{5, 5}, theme.White}, "the line's inside": {outlines.Point{2, 2}, theme.Red}, "beside its box": {outlines.Point{14, 15}, theme.White}, "an edge": {outlines.Point{5, 10}, theme.Black}} {
				to := at.To(c.of)
				if got := s.Img.RGBAAt(int(to[0]), int(to[1])); any(got) != c.want {
					f.Errorf("lying %v: %s is %v, not %v", lying, what, got, c.want)
				}
			}
			foot, head := at.To(outlines.Point{5, 0}), at.To(outlines.Point{5, 20})
			if up := head[1] < foot[1]; up == lying {
				f.Errorf("lying %v: the head is at %v, the foot at %v", lying, head, foot)
			}
		}
	})
}
