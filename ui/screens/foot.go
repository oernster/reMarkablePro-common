package screens

import (
	"image"
	"image/color"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// FootHeight is how tall the controls along the foot are.
const FootHeight = 76

// Where a control's sign and word sit from its left edge.
const (
	footSignX = 28
	footSignY = 38
	footWordX = 70
	footWordY = 57
)

// NoControl marks none of the controls along the foot.
const NoControl = -1

// Foot is the controls along the foot of an app's screens: a sign and a word
// each, spread evenly from Left up to the corner menu's button in Menu, which
// is drawn with them.
type Foot struct {
	Labels []string
	// Sign draws a control's sign about c's origin.
	Sign      func(c canvas.Canvas, control int, marked bool)
	Left, Top int
	Menu      image.Rectangle
}

func footStyle(marked bool) canvas.Style {
	if marked {
		return canvas.SansBold
	}
	return canvas.Sans
}

// FootCells are where a tap on each of f's controls counts, with the one at
// marked in bold.
func (p *Painter) FootCells(f Foot, marked int) []image.Rectangle {
	c := canvas.New(p.fonts, 1, 1)
	widths, sum := make([]int, len(f.Labels)), 0
	for i := range widths {
		widths[i] = footWordX + c.StyledWidth(f.Labels[i], StoryPx, footStyle(i == marked))
		sum += widths[i]
	}
	gap := (f.Menu.Min.X - f.Left - f.Left - sum) / (len(f.Labels) - 1)
	out := make([]image.Rectangle, len(widths))
	x := f.Left
	for i, w := range widths {
		out[i] = Rect(x, f.Top, w, FootHeight)
		x += w + gap
	}
	return out
}

// Foot draws f on c.
func (p *Painter) Foot(c canvas.Canvas, f Foot, marked int) {
	for i, r := range p.FootCells(f, marked) {
		f.Sign(c.Within(1, r.Min.Add(image.Pt(footSignX, footSignY))), i, i == marked)
		c.StyledText(f.Labels[i], r.Min.X+footWordX, r.Min.Y+footWordY, StoryPx, footStyle(i == marked), theme.Black, canvas.Start)
	}
	MenuControl(c, f.Menu)
}

// Strokes draws lines of one width in one colour, for a sign.
func Strokes(c canvas.Canvas, col color.Color, width float64, lines ...[][2]float64) {
	for _, l := range lines {
		c.Polyline(l, width, func(int) color.Color { return col })
	}
}

// Note draws a line said to the reader once, in the colour of notes, cut to
// room.
func Note(c canvas.Canvas, note string, x, y, room int, a canvas.Anchor) {
	c.SolidText(text.FitWords(note, c.Fits(room, StoryPx, true)), x, y, StoryPx, canvas.SansBold, theme.Red, a)
}
