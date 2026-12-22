package screens

import (
	"image"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Wording the shared screens use.
const (
	BackLabel     = "Back"
	PrevLabel     = "Previous"
	NextLabel     = "Next"
	pageCountForm = "Page %d of %d"
	// PageCountSample is the page count at its widest that a story can reach.
	PageCountSample = "Page 88 of 88"
)

// Button and story drawing.
const (
	menuTextDrop  = 28
	menuEdgeWidth = 6
	// inUseEdgeWidth marks the choice in use with a heavier border.
	inUseEdgeWidth = 16
	choiceTextDrop = 22
)

// The fault screen: its title's baseline, then its detail, wrapped.
const (
	faultTitleY = 600
	faultPx     = 64
	faultTextPx = 52
	faultStep   = 62
	faultLines  = 6
	faultMargin = 40
)

// Painter draws the shared screens in one layout's geometry.
type Painter struct {
	g     Geometry
	fonts *canvas.Fonts
}

// NewPainter is a painter for g drawing with fonts.
func NewPainter(g Geometry, fonts *canvas.Fonts) *Painter {
	return &Painter{g: g, fonts: fonts}
}

// frame starts a white frame the size of the layout.
func (p *Painter) frame() canvas.Canvas { return canvas.NewWhite(p.fonts, p.g.Width, p.g.Height) }

// Menu draws the menu screen: a button per label, top to bottom, each far
// larger than a fingertip.
func (p *Painter) Menu(labels []string) *image.RGBA {
	c := p.frame()
	for i, r := range p.g.Menu {
		c.Panel(r, Radius, menuEdgeWidth, nil, theme.Black)
		c.Text(labels[i], r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+menuTextDrop, MenuPx, true, theme.Black, canvas.Middle)
	}
	return c.Img
}

// Choices draws a choice screen: the title, a button per label (the one at
// marked with a heavier border; none when marked is out of range), then
// Back. A label too long for its button is cut with an ellipsis.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	c := p.frame()
	c.Text(title, p.g.Width/2, ChoiceTitleY, ChoiceTitlePx, true, theme.Black, canvas.Middle)
	buttons := p.g.ChoiceButtons(len(labels))
	px := ChoicePxFor(len(labels))
	for i, b := range buttons {
		label, edge := BackLabel, float64(menuEdgeWidth)
		if i < len(buttons)-1 {
			label = text.FitWords(labels[i], c.Fits(b.Dx()-2*Pad, px, true))
			if i == marked {
				edge = inUseEdgeWidth
			}
		}
		c.Panel(b, Radius, edge, nil, theme.Black)
		c.Text(label, b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2+choiceTextDrop, px, true, theme.Black, canvas.Middle)
	}
	return c.Img
}

// Fault draws a screen that states a problem in words, so a failure is never
// a blank or frozen page. The corner menu's button stays, in menu, so the app
// can be closed.
func (p *Painter) Fault(title, detail string, menu image.Rectangle) *image.RGBA {
	c := p.frame()
	mid := p.g.Width / 2
	c.Text(title, mid, faultTitleY, faultPx, true, theme.Black, canvas.Middle)
	lines := text.WrapWords(detail, c.Fits(p.g.Width-2*faultMargin, faultTextPx, false), faultLines)
	for i, line := range lines {
		c.Text(line, mid, faultTitleY+(i+2)*faultStep, faultTextPx, false, theme.Black, canvas.Middle)
	}
	MenuControl(c, menu)
	return c.Img
}
