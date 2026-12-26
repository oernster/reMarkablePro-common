package atlas

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// SignStroke is how thick the lines of a control's sign are.
const SignStroke = 6

type stroke = [][2]float64

// Sign draws a control's sign about the origin of its canvas.
type Sign func(canvas.Canvas)

// Control is one of a page's along the foot: Nav is what it is among the
// layout's. One with an Act of its own asks for that of At instead; one with no
// Sign is its label alone.
type Control struct {
	Label string
	Sign  Sign
	Nav   int
	Act   Act
	At    int
}

// The controls every atlas has.
var (
	Contents  = Control{Label: "Contents", Sign: squares, Nav: NavContents}
	Find      = Control{Label: "Find", Sign: glass, Nav: NavFind}
	notes     = Control{Label: atlas.NotesTitle, Sign: pencil, Nav: NavNotes}
	Bookmarks = Control{Label: "Bookmarks", Sign: ribbon, Nav: NavBookmarks}
	GoBack    = Control{Label: screens.BackLabel, Sign: leftward, Nav: NavBack}
	// ToList goes from a page of a subject to the list it opens on.
	ToList = Control{Label: "List", Sign: lines, Nav: NavFirst}
)

func strokes(c canvas.Canvas, of ...stroke) { screens.Strokes(c, theme.Black, SignStroke, of...) }

var square = stroke{{-26, -26}, {-6, -26}, {-6, -6}, {-26, -6}, {-26, -26}}

func shifted(l stroke, x, y float64) stroke {
	out := make(stroke, len(l))
	for i, p := range l {
		out[i] = [2]float64{p[0] + x, p[1] + y}
	}
	return out
}

func squares(c canvas.Canvas) {
	const across = 32
	strokes(c, square, shifted(square, across, 0), shifted(square, 0, across), shifted(square, across, across))
}

func glass(c canvas.Canvas) { screens.GlassSign(c, SignStroke) }

func ribbon(c canvas.Canvas) {
	strokes(c, stroke{{-18, -28}, {18, -28}, {18, 28}, {0, 12}, {-18, 28}, {-18, -28}})
}

func lines(c canvas.Canvas) {
	for y := -20.0; y <= 20; y += 20 {
		strokes(c, stroke{{-26, y}, {-20, y}}, stroke{{-9, y}, {27, y}})
	}
}

func leftward(c canvas.Canvas) {
	strokes(c, stroke{{28, 0}, {-26, 0}}, stroke{{-4, -22}, {-26, 0}, {-4, 22}})
}

func pencil(c canvas.Canvas) {
	strokes(c, stroke{{6, 28}, {-22, 28}, {-22, -26}, {18, -26}, {18, -12}})
	body := stroke{{-6, 14}, {-2, 0}, {22, -24}, {32, -14}, {8, 10}, {-6, 14}}
	c.Polygon(body, theme.White)
	strokes(c, body)
}

// Cross draws a cross about x, y, its arms reaching reach along each side.
func Cross(c canvas.Canvas, x, y, reach float64) {
	const wide = 9
	screens.Strokes(c, theme.Black, wide, stroke{{x - reach, y - reach}, {x + reach, y + reach}}, stroke{{x + reach, y - reach}, {x - reach, y + reach}})
}
