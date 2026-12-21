package screens

import (
	"fmt"
	"image"
	"math"
	"strings"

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
)

// storyLineH is the distance between two lines of story text.
func storyLineH() int { return lineH(StoryPx) }

// captionLineH is the distance between two lines of a caption.
func captionLineH() int { return lineH(StoryMetaPx) }

func lineH(px float64) int { return int(math.Ceil(px * storyLineGap)) }

// storyItem is one thing a story page draws, placed from the top of the
// story body: a line of text, a line of a caption or a picture in box.
type storyItem struct {
	y       int
	line    string
	caption bool
	picture image.Image
	box     image.Rectangle
}

// storyUnit is what a page never splits: a line, a picture with its caption
// or the gap between two blocks. Its items are placed from its own top.
type storyUnit struct {
	items []storyItem
	h     int
	gap   bool
}

// storyTitle is the headline's lines and how far a headline longer than
// storyTitleLines moves everything under it down.
func (p *Painter) storyTitle(c canvas.Canvas, title string) ([]string, int) {
	lines := text.WrapWords(title, c.Fits(p.g.StoryBody.Dx(), StoryTitlePx, true), storyTitleMaxLines)
	return lines, max(0, len(lines)-storyTitleLines) * lineH(StoryTitlePx)
}

// storyBody is where the story's body goes under its headline.
func (p *Painter) storyBody(c canvas.Canvas, v story.View) image.Rectangle {
	_, down := p.storyTitle(c, v.Title)
	body := p.g.StoryBody
	body.Min.Y += down
	return body
}

// storyLayout splits a story's body into its pages. Blocks are parted by a
// line's height, never at the top of a page; a unit that does not fit what
// is left of a page starts the next. There is always at least one page.
func (p *Painter) storyLayout(v story.View) [][]storyItem {
	c := p.frame()
	body := p.storyBody(c, v)
	bodyH := body.Dy()
	pages := [][]storyItem{{}}
	used := 0
	for _, u := range p.storyUnits(c, body, v) {
		if used > 0 && used+u.h > bodyH {
			pages = append(pages, []storyItem{})
			used = 0
		}
		if u.gap && used == 0 {
			continue
		}
		last := len(pages) - 1
		for _, it := range u.items {
			it.y += used
			pages[last] = append(pages[last], it)
		}
		used += u.h
	}
	return pages
}

// storyUnits turns the body's blocks into units in order, with a gap between
// two blocks; a block with nothing to show adds nothing.
func (p *Painter) storyUnits(c canvas.Canvas, body image.Rectangle, v story.View) []storyUnit {
	width := body.Dx()
	fits := c.Fits(width, StoryPx, false)
	var out []storyUnit
	for _, b := range v.Body {
		var units []storyUnit
		if b.Picture == nil && b.Caption == "" {
			words := strings.Fields(b.Text)
			// Every line holds at least one word, so the word count is
			// enough lines for the whole paragraph.
			for _, line := range text.WrapWords(b.Text, fits, len(words)) {
				units = append(units, storyUnit{items: []storyItem{{line: line}}, h: storyLineH()})
			}
		} else {
			units = append(units, pictureUnit(c, body, b))
		}
		if len(units) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, storyUnit{h: storyLineH(), gap: true})
		}
		out = append(out, units...)
	}
	return out
}

// pictureUnit is a picture, centred and as large as the body's width allows
// while it fits one page with its caption, then its caption centred under
// it. A picture that could not be had leaves its caption alone.
func pictureUnit(c canvas.Canvas, body image.Rectangle, b story.Block) storyUnit {
	lines := text.WrapWords(b.Caption, c.Fits(body.Dx(), StoryMetaPx, false), captionLines)
	captionH := len(lines) * captionLineH()
	var u storyUnit
	if b.Picture != nil {
		room := body.Dy() - captionH
		if len(lines) > 0 {
			room -= storyGap
		}
		src := b.Picture.Bounds().Size()
		if src.X > 0 && src.Y > 0 {
			scale := math.Min(float64(body.Dx())/float64(src.X), float64(room)/float64(src.Y))
			w, h := int(float64(src.X)*scale), int(float64(src.Y)*scale)
			if w > 0 && h > 0 {
				left := body.Min.X + (body.Dx()-w)/2
				u.items = append(u.items, storyItem{picture: b.Picture, box: image.Rect(left, 0, left+w, h)})
				u.h = h
				if len(lines) > 0 {
					u.h += storyGap
				}
			}
		}
	}
	for i, line := range lines {
		u.items = append(u.items, storyItem{y: u.h + i*captionLineH(), line: line, caption: true})
	}
	u.h += captionH
	return u
}

// StoryPages is how many pages the story takes in this layout.
func (p *Painter) StoryPages(v story.View) int { return len(p.storyLayout(v)) }

// Story draws one page of a story, with back as the wording of the button
// that leaves it: page counts from zero and is held inside the story's
// pages. Previous and Next appear only where there is a page to go to.
func (p *Painter) Story(v story.View, page int, back string) *image.RGBA {
	c := p.frame()
	g := p.g
	pages := p.storyLayout(v)
	page = max(0, min(page, len(pages)-1))

	left := g.StoryBody.Min.X
	width := g.StoryBody.Dx()
	titleLineH := lineH(StoryTitlePx)
	title, down := p.storyTitle(c, v.Title)
	for i, line := range title {
		c.Text(line, left, StoryTitleY+i*titleLineH, StoryTitlePx, true, theme.Black, canvas.Start)
	}
	c.Text(v.Published, left, StoryMetaY+down, StoryMetaPx, false, theme.Black, canvas.Start)
	note := text.FitWords(v.Note, c.Fits(width, StoryMetaPx, false))
	c.Text(note, left, StoryNoteY+down, StoryMetaPx, false, theme.Stale, canvas.Start)

	top := g.StoryBody.Min.Y + down
	for _, it := range pages[page] {
		switch {
		case it.picture != nil:
			c.Picture(it.picture, it.box.Add(image.Pt(0, top+it.y)))
		case it.caption:
			c.Text(it.line, left+width/2, top+it.y+StoryMetaPx, StoryMetaPx, false, theme.Black, canvas.Middle)
		default:
			c.Text(it.line, left, top+it.y+StoryPx, StoryPx, false, theme.Black, canvas.Start)
		}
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
