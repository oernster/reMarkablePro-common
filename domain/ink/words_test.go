package ink

import "testing"

// Words are typed or written, never both: what comes takes the place of what was
// there and nothing at all takes the place of nothing.
func TestWordsAreTypedOrWritten(t *testing.T) {
	t.Parallel()
	line := []Stroke{Drawn(Ballpoint, Black, []Point{{X: 1, Y: 1, W: 1}})}
	var none Words
	typed := none.Typing("a gem fair")
	written := typed.Written(line)
	if !none.Empty() || typed.Empty() || written.Empty() {
		t.Error("what is empty is told wrongly")
	}
	if written.Typed != "" || len(written.Strokes) != 1 {
		t.Errorf("ink over typing leaves %+v", written)
	}
	if w := typed.Written(nil); w.Typed != "a gem fair" {
		t.Errorf("no ink leaves %+v", w)
	}
	if w := written.Typing(""); len(w.Strokes) != 1 {
		t.Errorf("nothing typed leaves %+v", w)
	}
	if w := written.Typing("again"); len(w.Strokes) != 0 || w.Typed != "again" {
		t.Errorf("typing over ink leaves %+v", w)
	}
}

// Two words are the same where they are typed alike or drawn alike, to the last point.
func TestTheSameWords(t *testing.T) {
	t.Parallel()
	drawn := func(p Pen, h Hue, x float64) Words {
		return Words{Strokes: []Stroke{Drawn(p, h, []Point{{X: x, Y: 1, W: 1}})}}
	}
	of := []Words{{}, {Typed: "a"}, {Typed: "b"}, drawn(Ballpoint, Black, 1), drawn(Ballpoint, Black, 2), drawn(Ballpoint, Red, 1), drawn(Shader, Black, 1)}
	for i, a := range of {
		for j, b := range of {
			if a.Same(b) != (i == j) {
				t.Errorf("%+v and %+v", a, b)
			}
		}
	}
}

// What was settled is on tenths of a unit; settling it again leaves it.
func TestSettledStrokes(t *testing.T) {
	t.Parallel()
	once := Settled([]Stroke{Drawn(Ballpoint, Red, []Point{{X: 1.26, Y: 2.04, W: 3}})})
	if p := once[0].Points[0]; p != (Point{X: 1.3, Y: 2, W: 3}) || once[0].Hue != Red {
		t.Errorf("settled to %+v", once)
	}
	if !(Words{Strokes: once}).Same(Words{Strokes: Settled(once)}) {
		t.Error("settling twice changes it")
	}
}
