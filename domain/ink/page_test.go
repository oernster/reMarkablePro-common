package ink

import (
	"slices"
	"testing"
)

// strokes counts the ink on each layer.
func strokes(p Page) (out []int) {
	for _, l := range p.Layers {
		out = append(out, len(l.Strokes))
	}
	return out
}

func is(got []int, want ...int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// A page once made never changes: undo and saving depend on it.
func TestAPageIsNeverChangedInPlace(t *testing.T) {
	t.Parallel()
	a, b := line(0, 100, 50, 4), line(0, 100, 150, 4)
	p := Clean(Lined).Written(a, b)
	one := []int{0}
	for name, change := range map[string]func() Page{
		"written":  func() Page { return p.Written(a) },
		"rubbed":   func() Page { q, _ := p.Rubbed(Point{X: 50, Y: 50}, Point{X: 50, Y: 50}, 9); return q },
		"moved":    func() Page { return p.Replaced(one, ChangedAll(p.Taken(one), Shift(5, 5))) },
		"deleted":  func() Page { return p.Replaced(one, nil) },
		"emptied":  p.Emptied,
		"a layer":  p.Added,
		"hidden":   func() Page { return p.Hides(0) },
		"dropped":  p.Dropped,
		"a merger": func() Page { return p.Added().Merged() },
	} {
		q := change()
		if !is(strokes(p), 2) || p.Layers[0].Hidden || p.Layer().Strokes[0].Points[0] != a.Points[0] {
			t.Fatalf("%s changed the page it was made from", name)
		}
		if len(q.Layers) == 0 {
			t.Errorf("%s left no layer", name)
		}
	}
}

func TestWritingAndRubbingOnAPage(t *testing.T) {
	t.Parallel()
	p := Clean(Dotted)
	if !p.Blank() || p.Paper != Dotted {
		t.Error("a clean page is not blank")
	}
	p = p.Written(line(0, 100, 50, 4), line(0, 100, 150, 4))
	if p.Blank() || !p.Hides(0).Written().Layers[0].seen() {
		t.Error("writing does not show the layer written on")
	}
	q, gone := p.Rubbed(Point{X: 50, Y: 50}, Point{X: 50, Y: 50}, 9)
	if !is(strokes(q), 3) || gone != p.Layers[0].Strokes[0].Box() {
		t.Errorf("rubbed out %v leaving %v", gone, strokes(q))
	}
	if _, gone := p.Rubbed(Point{X: 50, Y: 500}, Point{X: 50, Y: 500}, 9); !gone.Empty() {
		t.Error("a rubber on clean paper took ink")
	}
	if _, gone := p.Hides(0).Rubbed(Point{X: 50, Y: 50}, Point{X: 50, Y: 50}, 9); !gone.Empty() {
		t.Error("a hidden layer was rubbed out")
	}
	if got := p.Replaced([]int{0}, nil); !is(strokes(got), 1) || got.Layer().Strokes[0].Points[0].Y != 150 {
		t.Error("the wrong stroke was taken out")
	}
	if e := p.Emptied(); !e.Blank() || e.Paper != Dotted {
		t.Error("emptying a page is wrong")
	}
}

func (l Layer) seen() bool { return !l.Hidden }

// Up to five layers.
func TestLayers(t *testing.T) {
	t.Parallel()
	light := Drawn(Highlighter, Yellow, []Point{{10, 10, 40}, {90, 10, 40}})
	p := Clean(Lined).Written(line(0, 100, 50, 4)).Added().Written(light, line(0, 100, 60, 4))
	if p.On != 1 || !is(strokes(p), 1, 2) {
		t.Fatalf("two layers are %v on %d", strokes(p), p.On)
	}
	var seen []Pen
	p.Seen(func(s Stroke) { seen = append(seen, s.Pen) })
	if len(seen) != 3 || seen[0] != Highlighter {
		t.Errorf("drawn in the order %v", seen)
	}
	seen = nil
	if p.Hides(1).Seen(func(s Stroke) { seen = append(seen, s.Pen) }); len(seen) != 1 {
		t.Errorf("with a layer hidden %v shows", seen)
	}
	for _, p := range []Page{p, p.Hides(1), p.Moved(-1)} {
		var under, added []Point
		over := line(0, 100, 70, 4)
		p.Seen(func(s Stroke) { under = append(under, s.Points[0]) }, over)
		p.Written(over).Seen(func(s Stroke) { added = append(added, s.Points[0]) })
		if !slices.Equal(under, added) {
			t.Errorf("a stroke under way is seen at %v, once written at %v", under, added)
		}
	}
	if p.Moves(1) || !p.Moves(-1) {
		t.Error("which way the upper layer can move is wrong")
	}
	if down := p.Moved(-1); !is(strokes(down), 2, 1) || down.On != 0 {
		t.Errorf("moved down: %v on %d", strokes(down), down.On)
	}
	if m := p.Merged(); !is(strokes(m), 3) || m.On != 0 || m.Layers[0].Strokes[0].Points[0].Y != 50 {
		t.Errorf("merged: %v on %d", strokes(m), m.On)
	}
	if d := p.Dropped(); !is(strokes(d), 1) || d.On != 0 {
		t.Errorf("dropped: %v on %d", strokes(d), d.On)
	}
	if d := p.Moved(-1).Dropped(); !is(strokes(d), 1) || d.On != 0 {
		t.Errorf("the lowest dropped: %v on %d", strokes(d), d.On)
	}
	if only := p.Dropped().Dropped(); !only.Blank() || len(only.Layers) != 1 {
		t.Error("dropping the only layer does not empty it")
	}
	for range MostLayers {
		p = p.Added()
	}
	if len(p.Layers) != MostLayers {
		t.Errorf("%d layers", len(p.Layers))
	}
}

func TestABook(t *testing.T) {
	t.Parallel()
	b := NewBook()
	b = b.With(b.Page().Written(line(0, 100, 50, 4)))
	longer := b.Longer()
	if longer.At != 1 || len(longer.Pages) != 2 || longer.Written() != 1 || !longer.Page().Blank() || len(b.Pages) != 1 {
		t.Errorf("longer by a page it is %+v", longer)
	}
	if s := longer.Shorter(); s.At != 0 || len(s.Pages) != 1 || s.Written() != 1 {
		t.Errorf("shorter by a page it is %+v", s)
	}
	if s := b.Shorter(); len(s.Pages) != 1 || s.Written() != 0 {
		t.Errorf("without its only page it is %+v", s)
	}
}
