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

// Story page drawing.
const (
	// storyTitleLines is how many lines a headline takes in the page's fixed
	// places; each line past them moves the date, the note and the body down.
	storyTitleLines = 2
	// storyTitleMaxLines is the most a headline takes before an ellipsis
	// cuts it: twice the most any of 84 BBC headlines needed (2026-12-21).
	storyTitleMaxLines = 2 * storyTitleLines
	storyLineGap       = 1.3
	storyButtonDrop    = 22
	storyEdgeWidth     = 6
	// captionLines is the most lines a picture's caption takes; a longer one
	// is cut with an ellipsis.
	captionLines = 3
	// pendingEdge outlines the place of a picture still being fetched.
	pendingEdge = 2
)

// storyLineH is the distance between two lines of story text.
func storyLineH() int { return lineH(StoryPx) }

// captionLineH is the distance between two lines of a caption.
func captionLineH() int { return lineH(StoryMetaPx) }

func lineH(px float64) int { return int(math.Ceil(px * storyLineGap)) }

// Story draws one page of a story, with back as the wording of the button
// that leaves it: page counts from zero and is held inside the story's
// pages. Previous and Next appear only where there is a page to go to.
func (p *Painter) Story(v story.View, page int, back string) *image.RGBA {
	return p.LaidStory(v, p.LayStory(v), page, back)
}

// LaidStory is Story for a story already laid out by LayStory, so turning a
// page of a long one does not lay it out again. v may differ from the story
// laid out only in pictures that have since arrived.
func (p *Painter) LaidStory(v story.View, l StoryLayout, page int, back string) *image.RGBA {
	c := p.frame()
	g := p.g
	pages := l.pages
	page = max(0, min(page, len(pages)-1))

	left := g.StoryBody.Min.X
	width := g.StoryBody.Dx()
	titleLineH := lineH(StoryTitlePx)
	down := l.down
	for i, line := range l.title {
		c.Text(line, left, StoryTitleY+i*titleLineH, StoryTitlePx, true, theme.Black, canvas.Start)
	}
	c.Text(v.Published, left, StoryMetaY+down, StoryMetaPx, false, theme.Black, canvas.Start)
	note := text.FitWords(v.Note, c.Fits(width, StoryMetaPx, false))
	c.Text(note, left, StoryNoteY+down, StoryMetaPx, false, theme.Stale, canvas.Start)

	top := g.StoryBody.Min.Y + down
	for _, it := range pages[page] {
		switch {
		case !it.box.Empty():
			box := it.box.Add(image.Pt(0, top+it.y))
			if pic := v.Body[it.block].Picture; pic != nil {
				c.Picture(pic, box)
			} else {
				c.Panel(box, 0, pendingEdge, nil, theme.Black)
			}
		case it.caption:
			c.Text(it.line, left+width/2, top+it.y+StoryMetaPx, StoryMetaPx, false, theme.Black, canvas.Middle)
		default:
			c.Text(it.line, left, top+it.y+StoryPx, StoryPx, it.heading, theme.Black, canvas.Start)
		}
	}

	p.PageBar(c, page, len(pages), back)
	return c.Img
}

// PageBar draws the buttons that turn a story's pages, for any screen read
// page by page: the way back worded back, Previous and Next only where there
// is a page to go to and the page count when there are several.
func (p *Painter) PageBar(c canvas.Canvas, page, pages int, back string) {
	g := p.g
	storyButton(c, g.StoryBack, back)
	if page > 0 {
		storyButton(c, g.StoryPrev, PrevLabel)
	}
	if page < pages-1 {
		storyButton(c, g.StoryNext, NextLabel)
	}
	if pages > 1 {
		r := g.StoryPageCount
		c.Text(fmt.Sprintf(pageCountForm, page+1, pages), r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+storyButtonDrop, StoryPx, false, theme.Black, canvas.Middle)
	}
}

func storyButton(c canvas.Canvas, r image.Rectangle, label string) {
	c.Panel(r, Radius, storyEdgeWidth, nil, theme.Black)
	c.Text(label, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+storyButtonDrop, StoryButtonPx, true, theme.Black, canvas.Middle)
}
