package notebook

import "remarkablepro-common/domain/ink"

// Tool is what the pen does on a page.
type Tool int

const (
	Writes Tool = iota
	Highlights
	Rubs
	RubsRound // out what is circled
	Selects
	tools // the number of them
)

// Rubber is the size of the eraser.
type Rubber int

const (
	SmallRubber Rubber = iota
	MiddleRubber
	LargeRubber
	Rubbers // the number of them
)

// reaches are how far a rubber takes ink from its middle, in the page's units.
var reaches = [Rubbers]float64{SmallRubber: 10, MiddleRubber: 26, LargeRubber: 60}

// Tools are those in hand, kept as they were last left. The
// highlighter has a thickness and a colour of its own.
type Tools struct {
	Tool                Tool
	Pen                 ink.Pen
	Thickness, Lighter  ink.Thickness
	Hue, HighlighterHue ink.Hue
	Rubber              Rubber
}

// firstTools are those of an app never written in.
var firstTools = Tools{Thickness: ink.Medium, Lighter: ink.Medium, HighlighterHue: ink.Yellow, Rubber: MiddleRubber}

// valid reports whether t, read from a file, names tools there are.
func (t Tools) valid() bool {
	return within(t.Tool, tools) && within(t.Pen, ink.Pens) && t.Pen != ink.Highlighter &&
		within(t.Thickness, ink.Thicknesses) && within(t.Lighter, ink.Thicknesses) &&
		within(t.Hue, ink.Hues) && within(t.HighlighterHue, ink.Hues) && within(t.Rubber, Rubbers)
}

func within[T ~int](v, of T) bool { return v >= 0 && v < of }

// Draws are the pen, the thickness and the colour that the tool in hand draws
// with.
func (t Tools) Draws() (ink.Pen, ink.Thickness, ink.Hue) {
	if t.Tool == Highlights {
		return ink.Highlighter, t.Lighter, t.HighlighterHue
	}
	return t.Pen, t.Thickness, t.Hue
}

// WithPen is t writing with another pen.
func (t Tools) WithPen(p ink.Pen) Tools {
	if p == ink.Highlighter {
		t.Tool = Highlights
		return t
	}
	t.Tool, t.Pen = Writes, p
	return t
}

// WithThickness and WithHue change what the tool in hand draws with.
func (t Tools) WithThickness(to ink.Thickness) Tools {
	if t.Tool == Highlights {
		t.Lighter = to
	} else {
		t.Thickness = to
	}
	return t
}

func (t Tools) WithHue(to ink.Hue) Tools {
	if t.Tool == Highlights {
		t.HighlighterHue = to
	} else {
		t.Hue = to
	}
	return t
}

// Take takes other tools in hand and remembers them. What was selected no
// longer is.
func (n *Notebook) Take(t Tools) {
	n.picked = nil
	if t != n.kit.tools {
		n.kit.tools = t
		n.kit.keep(t)
	}
}
