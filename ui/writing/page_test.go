package writing

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

var errFull = errors.New("no space left")

// at is the geometry of a layout with the corner menu where the apps have it.
func at(l surface.Layout) Geometry {
	g := screens.For(l, 1)
	const side, up = 64, 120
	return For(g, screens.Rect(g.Width-margin-side, g.Height-up, side, screens.FootHeight))
}

var (
	landscape, portrait = at(surface.Landscape), at(surface.Portrait)
	both                = []Geometry{landscape, portrait}
)

func (g Geometry) name() string { return fmt.Sprintf("%d by %d", g.Width, g.Height) }

func painterIn(t *testing.T, g Geometry) *Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return New(g, fonts)
}

// opens opens a notebook kept in books.
func opens(books *testkit.Notebooks[string], log *testkit.Log) *notebook.Notebook {
	const name = "Winter moth"
	return notebook.NewKit(nil, func(notebook.Tools) {}, log).Open(name, notebook.Place{
		Read:  func() (ink.Book, error) { return books.Read(name) },
		Write: func(b ink.Book) error { return books.Write(name, b) },
	})
}

func blank(t *testing.T) *notebook.Notebook {
	t.Helper()
	return opens(&testkit.Notebooks[string]{}, &testkit.Log{})
}

func through(n *notebook.Notebook, points ...ink.Point) {
	n.Down(points[0], surface.Plain)
	for _, p := range points[1:] {
		n.Moved(p, surface.Plain)
	}
	n.Up()
}

func across(y float64) []ink.Point {
	return []ink.Point{{X: 100, Y: y}, {X: 700, Y: y + 60}, {X: 1500, Y: y}, {X: 800, Y: y - 40}}
}

// filled is a page with a stroke of every pen on it, some of it selected.
func filled(t *testing.T) *notebook.Notebook {
	n := blank(t)
	first := n.Tools()
	for p := range ink.Pens {
		n.Take(first.WithPen(p).WithHue(ink.Hue(int(p) % int(ink.Hues))))
		through(n, across(300+150*float64(p))...)
	}
	first.Tool = notebook.Selects
	n.Take(first)
	through(n, ink.Point{X: 20, Y: 200}, ink.Point{X: 1600, Y: 200}, ink.Point{X: 1600, Y: 400}, ink.Point{X: 20, Y: 400})
	if _, any := n.Selected(); !any {
		t.Fatal("nothing is selected")
	}
	return n
}

// A page drawn again part by part is the page drawn whole, whatever is
// on it.
func TestPartsMakeTheWhole(t *testing.T) {
	t.Parallel()
	const (
		wide, tall = 541, 317 // to cut through everything somewhere
		rounding   = 1        // of 255, where a curve is traced from another edge
	)
	for _, g := range both {
		p := painterIn(t, g)
		n := filled(t)
		for _, l := range []Look{{}, {Lower: true}, {Open: Pens}, {Open: Layers}} {
			whole := p.Page(n, l)
			frame := image.NewRGBA(whole.Frame.Rect)
			for y := 0; y < g.Height; y += tall {
				for x := 0; x < g.Width; x += wide {
					part := image.Rect(x, y, x+wide, y+tall).Intersect(frame.Rect)
					d := p.Part(frame, n, l, part)
					if len(d.Spots) != len(whole.Spots) || d.Panel != whole.Panel {
						t.Fatalf("%s %+v: the part %v has %d places, the whole %d", g.name(), l, part, len(d.Spots), len(whole.Spots))
					}
				}
			}
			for i := range frame.Pix {
				if d := int(frame.Pix[i]) - int(whole.Frame.Pix[i]); d < -rounding || d > rounding {
					t.Errorf("%s %+v: the parts differ from the whole by %d at (%d, %d)", g.name(), l, d, i/pixel%g.Width, i/pixel/g.Width)
					break
				}
			}
		}
	}
}

// Ink is laid down in its own colour with no edges between it
// and the paper; a shader alone mixes them, darker where strokes cross.
func TestInkIsSolid(t *testing.T) {
	t.Parallel()
	p := painterIn(t, portrait)
	colours := func(pen ink.Pen, strokes int) map[color.RGBA]int {
		n := blank(t)
		n.Rule(ink.Plain)
		n.Take(n.Tools().WithPen(pen).WithHue(ink.Red))
		for i := range strokes {
			through(n, ink.Point{X: 100 + 200*float64(i), Y: 600}, ink.Point{X: 700 - 200*float64(i), Y: 900})
		}
		out := map[color.RGBA]int{}
		img := p.Page(n, Look{}).Frame
		for y := 600; y < 1200; y++ {
			for x := range img.Rect.Dx() {
				out[img.RGBAAt(x, y)]++
			}
		}
		return out
	}
	for pen := range ink.Shader {
		if got := colours(pen, 1); len(got) != 2 || got[theme.Ink(ink.Red)] == 0 {
			t.Errorf("%s is drawn in %v", penNames[pen], got)
		}
	}
	if one, two := colours(ink.Shader, 1), colours(ink.Shader, 2); len(one) != 2 || len(two) != 3 {
		t.Errorf("a shade is %v and two crossing are %v", one, two)
	}
}

// A highlighter goes beneath the ink already there.
func TestAHighlighterGoesBeneath(t *testing.T) {
	t.Parallel()
	g := portrait
	p := painterIn(t, g)
	n := blank(t)
	stroke := []ink.Point{{X: 300, Y: 800}, {X: 900, Y: 800}}
	through(n, stroke...)
	n.Take(n.Tools().WithPen(ink.Highlighter))
	through(n, stroke...)
	at := g.OnScreen(ink.Point{X: 600, Y: 800}, false)
	img := p.Page(n, Look{}).Frame
	if got := img.RGBAAt(int(at.X), int(at.Y)); got != theme.Black {
		t.Errorf("the ink is %v", got)
	}
	if got := img.RGBAAt(int(at.X), int(at.Y)+12); got != theme.Ink(ink.Yellow) {
		t.Errorf("beside it is %v", got)
	}
}

// inHandWith is the tool in hand when each of the choices is open.
var inHandWith = map[Panel]notebook.Tool{
	Pens: notebook.Writes, Highlighters: notebook.Highlights, Erasers: notebook.RubsRound, Selecting: notebook.Selects,
}

// What is selected on the half that does not show has no box or
// buttons on the one that does.
func TestASelectionOutOfSight(t *testing.T) {
	t.Parallel()
	p := painterIn(t, landscape)
	n := filled(t)
	copies := func(l Look) bool {
		return slices.ContainsFunc(p.Page(n, l).Spots, func(s Spot) bool { return s.Act == CopyInk })
	}
	if !copies(Look{}) || copies(Look{Lower: true}) || !p.Around(n, Look{Lower: true}).Empty() {
		t.Error("the buttons are not where the selection is")
	}
}

// The buttons of what is selected keep clear of Paste, wherever on the
// page it is.
func TestPasteKeepsClear(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		n := filled(t)
		n.Copy()
		shown := g.Shown(false)
		n.Delete()
		for y := shown.Y0; y < shown.Y1; y += 40 {
			n.Paste(ink.Box{X1: ink.Width, Y0: y, Y1: y})
			spots := p.Page(n, Look{}).Spots
			i := slices.IndexFunc(spots, func(s Spot) bool { return s.Act == PasteInk })
			if i < 0 {
				t.Fatal("there is no Paste")
			}
			for _, s := range spots {
				if s.Act != PasteInk && s.Box.Overlaps(spots[i].Box) {
					t.Errorf("%s: at %.0f %+v is over Paste", g.name(), y, s)
				}
			}
			n.Undo()
		}
	}
}

// Every word of a notebook is said whole and no two places to tap lie over
// each other, with as many pages and layers as there may be.
func TestANotebookFits(t *testing.T) {
	t.Parallel()
	const pages = 120
	n := filled(t)
	for range ink.MostLayers {
		n.Layer(notebook.LayerAdd)
	}
	first := n.Tools()
	first.Tool = notebook.Selects
	n.Take(first)
	n.OnLayer(0)
	through(n, ink.Point{X: 20, Y: 200}, ink.Point{X: 1600, Y: 200}, ink.Point{X: 1600, Y: 400}, ink.Point{X: 20, Y: 400})
	n.Copy()
	for range pages {
		n.AddPage()
	}
	for _, note := range []error{nil, errFull} {
		n.Saved(note)
		for _, g := range both {
			p := painterIn(t, g)
			for open := Shut; open <= Papers; open++ {
				if does, has := inHandWith[open]; has {
					held := n.Tools()
					held.Tool = does
					n.Take(held)
				}
				d := p.Page(n, Look{Open: open})
				what := fmt.Sprintf("%s with choices %d", g.name(), open)
				if len(d.Cut) != 0 {
					t.Errorf("%s cuts %q", what, d.Cut)
				}
				for i, s := range d.Spots {
					for _, o := range d.Spots[:i] {
						if s.Box.Overlaps(o.Box) {
							t.Errorf("%s has %+v over %+v", what, s, o)
						}
					}
				}
				if !d.Panel.In(g.Area) {
					t.Errorf("%s: the choices at %v leave the page", what, d.Panel)
				}
			}
		}
	}
}
