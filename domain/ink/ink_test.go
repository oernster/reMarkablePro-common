package ink

import (
	"math"
	"testing"
)

// line is a level stroke of width w at height y.
func line(x0, x1, y, w float64) Stroke {
	return Drawn(Ballpoint, Black, []Point{{x0, y, w}, {x1, y, w}})
}

func close(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestBoxes(t *testing.T) {
	t.Parallel()
	a, b := Box{0, 0, 10, 10}, Box{5, 5, 20, 30}
	if got := a.With(b); got != (Box{0, 0, 20, 30}) || a.With(Box{}) != a || (Box{}).With(b) != b {
		t.Errorf("together they are %v", got)
	}
	if !a.Meets(b) || a.Meets(Box{10, 0, 20, 10}) || a.Meets(Box{}) || (Box{}).Meets(a) {
		t.Error("which boxes meet is wrong")
	}
	if !a.Has(Point{X: 5, Y: 5}) || a.Has(Point{X: 10, Y: 5}) {
		t.Error("what a box has is wrong")
	}
	if a.Grown(1) != (Box{-1, -1, 11, 11}) || !(Box{}).Grown(5).Empty() {
		t.Error("a box grows wrongly")
	}
	if got := Covered([]Stroke{line(10, 20, 10, 2), line(10, 20, 50, 2)}); got != (Box{8, 8, 22, 52}) {
		t.Errorf("two strokes cover %v", got)
	}
}

// Each pen has its own answer to the hand.
func TestThePensAnswerTheHand(t *testing.T) {
	t.Parallel()
	const upright, flat = 0.2, 1.0
	o, right, up, slant := Point{}, Point{X: 1}, Point{Y: -1}, Point{X: 1, Y: 1}
	at := func(p Pen, pressure, lean float64, to Point) float64 { return p.Width(Medium, pressure, lean, o, to) }
	for p, wider := range map[Pen]bool{Ballpoint: true, Fineliner: false, Marker: true, Pencil: true, Mechanical: false, Paintbrush: true, Highlighter: false, Shader: false} {
		if (at(p, 1, upright, right) > at(p, 0, upright, right)) != wider {
			t.Errorf("pen %d pressed harder is wider: %v", p, !wider)
		}
		if (at(p, 1, flat, right) > at(p, 1, upright, right)) != (p == Pencil) {
			t.Errorf("pen %d is wrong lying flat", p)
		}
	}
	if thin, thick := at(Calligraphy, 1, 0, Point{X: 1, Y: -1}), at(Calligraphy, 1, 0, slant); thin >= thick/2 {
		t.Errorf("a calligraphy pen draws %v and %v", thin, thick)
	}
	if !close(at(Calligraphy, 1, 0, right), at(Calligraphy, 1, 0, up)) {
		t.Error("across and down are not alike to a calligraphy pen")
	}
	if a, b, c := Marker.Width(Thin, 1, 0, o, right), Marker.Width(Medium, 1, 0, o, right), Marker.Width(Thick, 1, 0, o, right); a >= b || b >= c {
		t.Errorf("the thicknesses are %v, %v and %v", a, b, c)
	}
	if !Highlighter.Beneath() || Shader.Beneath() {
		t.Error("only a highlighter lies beneath")
	}
}

// A rubber across the middle of a line leaves both its ends.
func TestRubbingOut(t *testing.T) {
	t.Parallel()
	s := line(100, 300, 100, 4)
	left, any := s.rubbed(Point{X: 200, Y: 50}, Point{X: 200, Y: 150}, 10)
	if !any || len(left) != 2 {
		t.Fatalf("it left %d pieces", len(left))
	}
	a, b := left[0].Points, left[1].Points
	if end, begin := a[len(a)-1].X, b[0].X; end < 184 || end > 188 || begin < 212 || begin > 216 || a[0].X != 100 || b[len(b)-1].X != 300 {
		t.Errorf("the pieces are %v and %v", a, b)
	}
	if left, any := s.rubbed(Point{X: 100, Y: 100}, Point{X: 300, Y: 100}, 10); !any || len(left) != 0 {
		t.Errorf("rubbed along it left %v", left)
	}
	if _, any := s.rubbed(Point{X: 200, Y: 300}, Point{X: 200, Y: 300}, 10); any {
		t.Error("a rubber far off took ink")
	}
	crooked := Drawn(Ballpoint, Black, []Point{{0, 0, 2}, {0, 200, 2}, {200, 200, 2}})
	if _, any := crooked.rubbed(Point{X: 150, Y: 50}, Point{X: 150, Y: 50}, 10); any {
		t.Error("a rubber inside the corner of a line took ink")
	}
	dot := Drawn(Ballpoint, Black, []Point{{50, 50, 4}})
	if left, any := dot.rubbed(Point{X: 50, Y: 50}, Point{X: 50, Y: 50}, 5); !any || len(left) != 0 {
		t.Error("a dot is not rubbed out")
	}
}

// What is more than half inside a loop is taken.
func TestCircling(t *testing.T) {
	t.Parallel()
	loop := []Point{{X: 0, Y: 0}, {X: 200, Y: 0}, {X: 200, Y: 200}, {X: 0, Y: 200}}
	p := Clean(Lined).Written(line(150, 240, 100, 2), line(50, 150, 100, 2), line(170, 300, 100, 2), Drawn(Marker, Red, []Point{{20, 20, 9}}))
	if got := p.Circled(loop); len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 3 {
		t.Errorf("circled %v", got)
	}
	if got := p.Hides(0).Circled(loop); got != nil {
		t.Errorf("circled %v on a hidden layer", got)
	}
}

func TestMovingResizingAndTurning(t *testing.T) {
	t.Parallel()
	s := line(100, 200, 100, 4)
	if got := s.Changed(Shift(10, 20)).Points[1]; got != (Point{210, 120, 4}) {
		t.Errorf("moved to %v", got)
	}
	about, from := Point{X: 100, Y: 100}, Point{X: 200, Y: 200}
	twice := s.Changed(Resize(about, from, Point{X: 300, Y: 250})).Points[1]
	if !close(twice.X, 300) || !close(twice.Y, 100) || !close(twice.W, 8) {
		t.Errorf("at twice the size it ends at %v", twice)
	}
	if mirrored := s.Changed(Resize(about, from, Point{X: 0, Y: 200})).Points[1]; !close(mirrored.X, 0) || !close(mirrored.W, 4) {
		t.Errorf("mirrored it ends at %v", mirrored)
	}
	if small := s.Changed(Resize(about, from, about)).Points[1]; !close(small.X, 105) {
		t.Errorf("at its smallest it ends at %v", small)
	}
	if flat := s.Changed(Resize(about, Point{X: 200, Y: 100}, Point{X: 300, Y: 100})).Points[1]; !close(flat.X, 300) || !close(flat.Y, 100) {
		t.Errorf("something flat ends at %v", flat)
	}
	turned := ChangedAll([]Stroke{s}, Turn(about, Point{X: 150, Y: 100}, Point{X: 100, Y: 170}))[0].Points[1]
	if !close(turned.X, 100) || !close(turned.Y, 200) || !close(turned.W, 4) {
		t.Errorf("turned a quarter it ends at %v", turned)
	}
}

// drawnBy is a stroke through corners with an unsteady hand.
func drawnBy(wobble float64, corners ...Point) (out []Point) {
	const each = 40
	for i := range corners[1:] {
		for n := range each {
			p := corners[i].towards(corners[i+1], float64(n)/each)
			shake := wobble * math.Sin(float64(i*each+n))
			out = append(out, Point{p.X + shake, p.Y - shake, 4})
		}
	}
	return append(out, corners[len(corners)-1])
}

func TestStraightening(t *testing.T) {
	t.Parallel()
	const wobble = 5
	three := []Point{{X: 100, Y: 500}, {X: 300, Y: 100}, {X: 600, Y: 450}, {X: 100, Y: 500}}
	four := []Point{{X: 100, Y: 100}, {X: 500, Y: 100}, {X: 500, Y: 300}, {X: 100, Y: 300}, {X: 104, Y: 110}}
	for name, c := range map[string]struct {
		drawn   []Point
		corners int
	}{
		"a line":         {drawnBy(wobble, Point{X: 100, Y: 100}, Point{X: 600, Y: 140}), 2},
		"a triangle":     {drawnBy(wobble, three...), 4},
		"a rectangle":    {drawnBy(wobble, four...), 5},
		"an oval":        {drawnBy(wobble, oval(Box{100, 100, 500, 300})...), ovalSides + 1},
		"writing":        {drawnBy(1, Point{X: 0, Y: 0}, Point{X: 20, Y: 0}), 0},
		"an open curve":  {drawnBy(wobble, Point{X: 100, Y: 100}, Point{X: 300, Y: 300}, Point{X: 500, Y: 100}), 0},
		"a star":         {drawnBy(0, Point{X: 100, Y: 0}, Point{X: 160, Y: 190}, Point{X: 0, Y: 70}, Point{X: 200, Y: 70}, Point{X: 40, Y: 190}, Point{X: 100, Y: 0}), 0},
		"there and back": {drawnBy(0, Point{X: 100, Y: 100}, Point{X: 500, Y: 100}, Point{X: 100, Y: 102}), 0},
		"a dot":          {[]Point{{100, 100, 4}}, 0},
	} {
		got, is := Straightened(c.drawn)
		if is != (c.corners > 0) || len(got) != c.corners {
			t.Errorf("%s has %d corners, %v", name, len(got), is)
			continue
		}
		if is && !close(got[0].W, got[len(got)-1].W) {
			t.Errorf("%s has widths %v and %v", name, got[0].W, got[len(got)-1].W)
		}
	}
	if got, _ := Straightened(drawnBy(0, four...)); !close(got[0].X, 100) || !close(got[2].Y, 300) {
		t.Errorf("the rectangle is %v", got)
	}
}
