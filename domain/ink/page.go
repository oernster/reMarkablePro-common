package ink

import "slices"

// MostLayers is how many layers a page may have.
const MostLayers = 5

// Paper is what a page is ruled with.
type Paper int

const (
	Lined Paper = iota
	Squared
	Dotted
	Plain
	Papers // the number of them
)

// Layer is a sheet of ink over or under others.
type Layer struct {
	Hidden  bool
	Strokes []Stroke
}

// Page is a page of a notebook. Its layers are the lowest first; On is the one
// written on.
type Page struct {
	Paper  Paper
	Layers []Layer
	On     int
}

// Clean is a page with no ink.
func Clean(p Paper) Page { return Page{Paper: p, Layers: make([]Layer, 1)} }

// Blank reports whether a page has no ink on any layer.
func (p Page) Blank() bool {
	return !slices.ContainsFunc(p.Layers, func(l Layer) bool { return len(l.Strokes) > 0 })
}

// Layer is the one written on.
func (p Page) Layer() Layer { return p.Layers[p.On] }

// with is p with the layer written on in place of the one it has.
func (p Page) with(l Layer) Page {
	p.Layers = slices.Clone(p.Layers)
	p.Layers[p.On] = l
	return p
}

// Seen visits the strokes that show, in the order they are drawn: those that
// lie beneath all others, then each layer's. The strokes under way are visited
// as Written would add them, without the copy it makes: a page is seen at every
// movement of the pen.
func (p Page) Seen(visit func(Stroke), underWay ...Stroke) {
	for _, beneath := range []bool{true, false} {
		some := func(strokes []Stroke) {
			for _, s := range strokes {
				if s.Pen.Beneath() == beneath {
					visit(s)
				}
			}
		}
		for i, l := range p.Layers {
			writing := i == p.On && len(underWay) > 0
			if l.Hidden && !writing {
				continue
			}
			some(l.Strokes)
			if writing {
				some(underWay)
			}
		}
	}
}

// Written is p with strokes added to the layer written on, which then shows.
func (p Page) Written(strokes ...Stroke) Page {
	return p.with(Layer{Strokes: slices.Concat(p.Layer().Strokes, strokes)})
}

// Rubbed is p with a rubber of radius r drawn from a to b over the layer
// written on, else none on one that is hidden; it says where ink went.
func (p Page) Rubbed(a, b Point, r float64) (Page, Box) {
	if p.Layer().Hidden {
		return p, Box{}
	}
	var out []Stroke
	var gone Box
	for _, s := range p.Layer().Strokes {
		left, any := s.rubbed(a, b, r)
		if !any {
			out = append(out, s)
			continue
		}
		gone = gone.With(s.box)
		out = append(out, left...)
	}
	if gone.Empty() {
		return p, gone
	}
	return p.with(Layer{Strokes: out}), gone
}

// Circled are the places of the strokes a loop takes on the layer written on,
// none on one that is hidden.
func (p Page) Circled(loop []Point) (at []int) {
	if p.Layer().Hidden {
		return nil
	}
	for i, s := range p.Layer().Strokes {
		if s.circled(loop) {
			at = append(at, i)
		}
	}
	return at
}

// Taken are the strokes at places on the layer written on.
func (p Page) Taken(at []int) []Stroke {
	out := make([]Stroke, len(at))
	for n, i := range at {
		out[n] = p.Layer().Strokes[i]
	}
	return out
}

// Replaced is p with others in place of the strokes at places, in order; none
// takes them out.
func (p Page) Replaced(at []int, by []Stroke) Page {
	l := p.Layer()
	l.Strokes = slices.Clone(l.Strokes)
	if by != nil {
		for n, i := range at {
			l.Strokes[i] = by[n]
		}
		return p.with(l)
	}
	for _, i := range slices.Backward(at) {
		l.Strokes = slices.Delete(l.Strokes, i, i+1)
	}
	return p.with(l)
}

// Emptied is p with no ink; its paper stays.
func (p Page) Emptied() Page { return Clean(p.Paper) }

// Added is p with a layer over the one written on, to be written on next. A
// page with every layer it may have stays as it is.
func (p Page) Added() Page {
	if len(p.Layers) == MostLayers {
		return p
	}
	p.Layers = slices.Insert(slices.Clone(p.Layers), p.On+1, Layer{})
	p.On++
	return p
}

// Hides is p with a layer hidden, else shown again.
func (p Page) Hides(at int) Page {
	p.Layers = slices.Clone(p.Layers)
	p.Layers[at].Hidden = !p.Layers[at].Hidden
	return p
}

// Moves reports whether the layer written on has one by places over it.
func (p Page) Moves(by int) bool { return p.On+by >= 0 && p.On+by < len(p.Layers) }

// Moved is p with the layer written on moved by places.
func (p Page) Moved(by int) Page {
	p.Layers = slices.Clone(p.Layers)
	p.Layers[p.On], p.Layers[p.On+by] = p.Layers[p.On+by], p.Layers[p.On]
	p.On += by
	return p
}

// Merged is p with the layer written on joined to the one beneath it, which
// shows.
func (p Page) Merged() Page {
	below := Layer{Strokes: slices.Concat(p.Layers[p.On-1].Strokes, p.Layer().Strokes)}
	return p.Dropped().with(below)
}

// Dropped is p without the layer written on, the one beneath being written on
// next. The only layer is emptied.
func (p Page) Dropped() Page {
	if len(p.Layers) == 1 {
		return p.Emptied()
	}
	p.Layers = slices.Delete(slices.Clone(p.Layers), p.On, p.On+1)
	p.On = max(p.On-1, 0)
	return p
}

// Book is a notebook; At is the page showing.
type Book struct {
	Pages []Page
	At    int
}

// NewBook is a notebook of one clean page.
func NewBook() Book { return Book{Pages: []Page{Clean(Lined)}} }

// Page is the one showing.
func (b Book) Page() Page { return b.Pages[b.At] }

// With is b with p in place of the page showing.
func (b Book) With(p Page) Book {
	b.Pages = slices.Clone(b.Pages)
	b.Pages[b.At] = p
	return b
}

// Longer is b with a clean page after the one showing, on the same paper and
// showing next.
func (b Book) Longer() Book {
	b.Pages = slices.Insert(slices.Clone(b.Pages), b.At+1, Clean(b.Page().Paper))
	b.At++
	return b
}

// Shorter is b without the page showing; the last one left is emptied.
func (b Book) Shorter() Book {
	if len(b.Pages) == 1 {
		return b.With(b.Page().Emptied())
	}
	b.Pages = slices.Delete(slices.Clone(b.Pages), b.At, b.At+1)
	b.At = min(b.At, len(b.Pages)-1)
	return b
}

// Written is how many pages have ink.
func (b Book) Written() (n int) {
	for _, p := range b.Pages {
		if !p.Blank() {
			n++
		}
	}
	return n
}
