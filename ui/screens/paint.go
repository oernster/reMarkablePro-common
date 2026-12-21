package screens

import (
	"fmt"
	"image"
	"math"

	"remarkablepro-common/application/story"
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
	inUseEdgeWidth  = 16
	choiceTextDrop  = 22
	storyTitleLines = 2
	storyLineGap    = 1.3
	storyButtonDrop = 22
	storyEdgeWidth  = 6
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
	for i, b := range buttons {
		label, edge := BackLabel, float64(menuEdgeWidth)
		if i < len(buttons)-1 {
			label = text.FitWords(labels[i], c.Fits(b.Dx()-2*Pad, ChoicePx, true))
			if i == marked {
				edge = inUseEdgeWidth
			}
		}
		c.Panel(b, Radius, edge, nil, theme.Black)
		c.Text(label, b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2+choiceTextDrop, ChoicePx, true, theme.Black, canvas.Middle)
	}
	return c.Img
}

// storyLineH is the distance between two lines of story text.
func storyLineH() int { return int(math.Ceil(StoryPx * storyLineGap)) }

// StoryPages splits a story's text into the pages the story page shows.
func (p *Painter) StoryPages(v story.View) [][]string {
	perPage := p.g.StoryBody.Dy() / storyLineH()
	return text.PageLines(v.Paragraphs, p.frame().Fits(p.g.StoryBody.Dx(), StoryPx, false), perPage)
}

// Story draws one page of a story, with back as the wording of the button
// that leaves it: page counts from zero and is held inside the story's
// pages. Previous and Next appear only where there is a page to go to.
func (p *Painter) Story(v story.View, page int, back string) *image.RGBA {
	c := p.frame()
	g := p.g
	pages := p.StoryPages(v)
	page = max(0, min(page, len(pages)-1))

	left := g.StoryBody.Min.X
	width := g.StoryBody.Dx()
	titleLineH := int(math.Ceil(StoryTitlePx * storyLineGap))
	for i, line := range text.WrapWords(v.Title, c.Fits(width, StoryTitlePx, true), storyTitleLines) {
		c.Text(line, left, StoryTitleY+i*titleLineH, StoryTitlePx, true, theme.Black, canvas.Start)
	}
	c.Text(v.Published, left, StoryMetaY, StoryMetaPx, false, theme.Black, canvas.Start)
	note := text.FitWords(v.Note, c.Fits(width, StoryMetaPx, false))
	c.Text(note, left, StoryNoteY, StoryMetaPx, false, theme.Stale, canvas.Start)

	for i, line := range pages[page] {
		y := g.StoryBody.Min.Y + StoryPx + i*storyLineH()
		c.Text(line, left, y, StoryPx, false, theme.Black, canvas.Start)
	}

	storyButton(c, g.StoryBack, back)
	if page > 0 {
		storyButton(c, g.StoryPrev, PrevLabel)
	}
	if page < len(pages)-1 {
		storyButton(c, g.StoryNext, NextLabel)
	}
	if len(pages) > 1 {
		r := g.StoryPageCount
		c.Text(fmt.Sprintf(pageCountForm, page+1, len(pages)), r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+storyButtonDrop, StoryPx, false, theme.Black, canvas.Middle)
	}
	return c.Img
}

func storyButton(c canvas.Canvas, r image.Rectangle, label string) {
	c.Panel(r, Radius, storyEdgeWidth, nil, theme.Black)
	c.Text(label, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+storyButtonDrop, StoryButtonPx, true, theme.Black, canvas.Middle)
}
