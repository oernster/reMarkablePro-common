// Package gamepage is the page every board game's app draws on: its head and foot, its buttons, the plate of a
// player and the menu over a corner. What is drawn as something to tap is what answers, as on every spots.Sheet.
package gamepage

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"
)

// Sizes every page keeps to: Foot is how tall the row along the foot is and Head where the line under the title
// is. Label is the least size of a label or a note, Said that of a sentence, a button or a figure; Target is the
// least side of what answers a tap.
const (
	Foot   = 150
	Head   = 130
	Label  = 30
	Said   = 34
	Target = 90
	Margin = 40
)

const (
	corner = 10 // of a button
	inside = 7  // from a button's edge to its label
	edge   = screens.ButtonEdge
)

// Page is a page being drawn; Menu is what a tap on its corner asks for.
type Page[A any] struct {
	spots.Sheet[A]
	W, H int
	Wide bool
	Menu A
}

// New is a white page of a layout.
func New[A any](f *canvas.Fonts, l surface.Layout, menu A) *Page[A] {
	p := &Page[A]{W: screens.ShortSide, H: screens.LongSide, Wide: l == surface.Landscape, Menu: menu}
	if p.Wide {
		p.W, p.H = p.H, p.W
	}
	p.Canvas = canvas.NewWhite(f, p.W, p.H)
	return p
}

// Fit draws one line made smaller, down to least, until it fits room; it is cut where that is not enough.
func (p *Page[A]) Fit(s string, x, y, room, px, least int, st canvas.Style, col color.Color, a canvas.Anchor) {
	for px > least && p.StyledWidth(s, px, st) > room {
		px--
	}
	if !p.StyledFits(room, px, st)(s) {
		p.Cut = append(p.Cut, s)
	}
	p.StyledText(s, x, y, px, st, col, a)
}

// Say draws one line that has room.
func (p *Page[A]) Say(s string, x, y, room, px int, st canvas.Style, a canvas.Anchor) {
	p.Fit(s, x, y, room, px, px, st, theme.Black, a)
}

// Tell draws a sentence in most lines at most and answers the baseline after the last.
func (p *Page[A]) Tell(s string, x, y, room, px, step, most int, st canvas.Style, a canvas.Anchor) int {
	lines := p.Wrapped(s, room, most+1, px, st)
	if len(lines) > most {
		p.Cut = append(p.Cut, s)
		lines = lines[:most]
	}
	for i, l := range lines {
		p.StyledText(l, x, y+i*step, px, st, theme.Black, a)
	}
	return y + len(lines)*step
}

// A name written by hand stands on the line as a word of a size would: this much of the size is over the line
// and this much under it. It takes at most a part of the room.
const (
	overLine, underLine = 1.0, 0.3
	mostOfRoom          = 0.6
	unitMost            = 1 // pixels to a unit of the ink
)

func written(w ink.Words, px, room int) int {
	b := ink.Covered(w.Strokes)
	if b.Empty() {
		return 0
	}
	tall := float64(px) * (overLine + underLine)
	by := math.Min(unitMost, tall/(b.Y1-b.Y0))
	return int(math.Min(math.Ceil((b.X1-b.X0)*by), float64(room)*mostOfRoom))
}

// Names draws a line of words, some of them written by hand, made smaller down to least until it fits room.
func (p *Page[A]) Names(of []ink.Words, x, y, room, px, least int, st canvas.Style, col color.RGBA, a canvas.Anchor) {
	wide := func() (w int) {
		for _, o := range of {
			w += p.StyledWidth(o.Typed, px, st) + written(o, px, room)
		}
		return w
	}
	for px > least && wide() > room {
		px--
	}
	w := wide()
	if w > room {
		p.Cut = append(p.Cut, of[0].Typed)
	}
	x -= map[canvas.Anchor]int{canvas.Middle: w / 2, canvas.End: w}[a]
	for _, o := range of {
		if o.Typed != "" {
			p.StyledText(o.Typed, x, y, px, st, col, canvas.Start)
			x += p.StyledWidth(o.Typed, px, st)
			continue
		}
		each := written(o, px, room)
		strokes := o.Strokes
		if col == theme.White {
			strokes = nil
			for _, s := range o.Strokes {
				strokes = append(strokes, ink.Drawn(s.Pen, ink.White, s.Points))
			}
		}
		top := y - int(float64(px)*overLine)
		writing.Small(p.Img, strokes, ink.Covered(strokes), image.Rect(x, top, x+each, y+int(float64(px)*underLine)), unitMost, false)
		x += each
	}
}

// Box draws a round-cornered white box with an edge of a width.
func (p *Page[A]) Box(r image.Rectangle, width float64) {
	p.Panel(r, corner+2, width, theme.White, theme.Black)
}

// Rule draws a line across from one place to another.
func (p *Page[A]) Rule(x1, x2, y, width int, col color.Color) {
	p.Canvas.Fill(image.Rect(x1, y-width/2, x2, y-width/2+width), col)
}

// Choice is a button: a name with another line under it, where there is one.
type Choice struct {
	Name  ink.Words
	Under string
	On    bool
}

// Push draws a button that asks for act.
func (p *Page[A]) Push(r image.Rectangle, c Choice, px int, st canvas.Style, act A, at int) {
	const under, underDrop, rise = 32, 44, 22
	ground, col := theme.White, theme.Black
	if c.On {
		ground, col = col, ground
	}
	p.Panel(r, corner, edge, ground, theme.Black)
	mid, y := (r.Min.X+r.Max.X)/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px)
	if c.Under != "" {
		y -= rise
		p.Fit(c.Under, mid, y+underDrop, r.Dx()-2*inside, under, Label, canvas.Sans, col, canvas.Middle)
	}
	p.Names([]ink.Words{c.Name}, mid, y, r.Dx()-2*inside, px, Said, st, col, canvas.Middle)
	p.Spot(r, act, at)
}

// Button draws a button of a word or two; strong is one that stands out.
func (p *Page[A]) Button(r image.Rectangle, label string, strong bool, px int, act A, at int) {
	p.Push(r, Choice{Name: ink.Words{Typed: label}, On: strong}, px, canvas.SansBold, act, at)
}

// Choices draws buttons side by side across r. Each asks for act, at counting them from first.
func (p *Page[A]) Choices(r image.Rectangle, of []Choice, px int, act A, first int) {
	st := canvas.SansBold
	if px < bold {
		st = canvas.Sans
	}
	for i, c := range of {
		p.Push(Across(r, len(of), i, apart), c, px, st, act, first+i)
	}
}

const (
	bold  = 40 // the least size of a choice in bold
	apart = 14 // between choices
)

// Across is place i of n side by side in r, with a gap between them.
func Across(r image.Rectangle, n, i, gap int) image.Rectangle {
	each := (r.Dx() + gap) / n
	return image.Rect(r.Min.X+i*each, r.Min.Y, r.Min.X+(i+1)*each-gap, r.Max.Y)
}

// Step draws an arrow in a box, to the right for 1 and to the left for -1. End is one that goes all the way.
// One that leads nowhere is grey and does not answer.
func (p *Page[A]) Step(r image.Rectangle, way int, end, leads bool, act A, at int) {
	const tip, back, high, bar = 22, 16, 26, 28
	col := screens.InkOf(leads)
	p.Panel(r, corner, edge, theme.White, col)
	m, n, s := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2, float64(way)
	p.Polygon([][2]float64{{m + s*tip, n}, {m - s*back, n - high}, {m - s*back, n + high}}, col)
	if end {
		p.Line(m+s*bar, n-high, m+s*bar, n+high, edge+edge, col)
	}
	if leads {
		p.Spot(r, act, at)
	}
}

// Titled draws the head of a page: the app's mark, a title and a line under it.
func (p *Page[A]) Titled(title, under string, mark image.Image) {
	const top, tall, titleY, titlePx, underY, underPx, beside = 10, 108, 70, 64, 113, 32, 420
	p.Mark(mark, Margin, top, tall)
	p.Fit(title, p.W/2, titleY, p.W-beside, titlePx, Said, canvas.SerifBold, theme.Black, canvas.Middle)
	p.Fit(under, p.W/2, underY, p.W-beside, underPx, Label, canvas.SerifItalic, theme.Black, canvas.Middle)
	p.Rule(0, p.W, Head, 3, theme.Black)
}

// Mark draws the app's mark so tall; nothing where it could not be read. It answers where it ends.
func (p *Page[A]) Mark(mark image.Image, x, y, tall int) int {
	if mark == nil {
		return x
	}
	b := mark.Bounds()
	r := screens.Rect(x, y, tall*b.Dx()/b.Dy(), tall)
	p.Picture(mark, r)
	return r.Max.X
}
