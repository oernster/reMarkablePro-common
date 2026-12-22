package screens

import (
	"image"
	"math"
	"strings"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
)

// storyItem is one thing a story page draws, placed from the top of the
// story body: a line of text, a line of a heading or a caption, else the
// picture of the body's block number block, in box.
type storyItem struct {
	y       int
	line    string
	heading bool
	caption bool
	block   int
	box     image.Rectangle
}

// storyUnit is what a page never splits: a line, a picture with its caption
// or the gap between two blocks. Its items are placed from its own top. keep
// holds it on the page of the unit after it, as a heading is.
type storyUnit struct {
	items []storyItem
	h     int
	gap   bool
	keep  bool
}

// StoryLayout is a story split into pages for one layout.
type StoryLayout struct {
	title []string
	down  int
	pages [][]storyItem
}

// Down is how far a headline longer than its room moved everything under it.
func (l StoryLayout) Down() int { return l.down }

// Pages is how many pages the story takes, at least one.
func (l StoryLayout) Pages() int { return len(l.pages) }

// Holds reports whether page shows the picture of the body's block number
// block, so a picture that arrives is drawn only where it is being looked at.
func (l StoryLayout) Holds(page, block int) bool {
	if page < 0 || page >= len(l.pages) {
		return false
	}
	for _, it := range l.pages[page] {
		if !it.box.Empty() && it.block == block {
			return true
		}
	}
	return false
}

// LayStory splits a story into its pages.
func (p *Painter) LayStory(v story.View) StoryLayout {
	title, down := p.storyTitle(p.frame(), v.Title)
	return StoryLayout{title: title, down: down, pages: p.storyLayout(v)}
}

// StoryPages is how many pages the story takes in this layout.
func (p *Painter) StoryPages(v story.View) int { return len(p.storyLayout(v)) }

// storyTitle is the headline's lines and how far a headline longer than
// the geometry leaves room for moves everything under it down.
func (p *Painter) storyTitle(c canvas.Canvas, title string) ([]string, int) {
	lines := text.WrapWords(title, c.Fits(p.g.StoryBody.Dx(), StoryTitlePx, true), storyTitleMaxLines)
	return lines, max(0, len(lines)-p.g.StoryTitleLines) * lineH(StoryTitlePx)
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
// is left of a page starts the next, as does a heading whose following unit
// would not fit with it. There is always at least one page.
func (p *Painter) storyLayout(v story.View) [][]storyItem {
	c := p.frame()
	body := p.storyBody(c, v)
	bodyH := body.Dy()
	pages := [][]storyItem{{}}
	used := 0
	units := p.storyUnits(c, body, v)
	for i, u := range units {
		if used > 0 && used+heldHeight(units[i:]) > bodyH {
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

// heldHeight is the height the first unit needs on its page: its own,
// with those after it for as long as each is kept with the next.
func heldHeight(units []storyUnit) int {
	h := 0
	for i, u := range units {
		h += u.h
		if !u.keep && (!u.gap || i == 0) {
			break
		}
	}
	return h
}

// storyUnits turns the body's blocks into units in order, with a gap between
// two blocks but none under a heading; a block with nothing to show adds
// nothing.
func (p *Painter) storyUnits(c canvas.Canvas, body image.Rectangle, v story.View) []storyUnit {
	var out []storyUnit
	// headed is the height of the headings directly above the block at hand,
	// which a picture under them leaves room for on its page.
	headed, underHeading := 0, false
	for n, b := range v.Body {
		var units []storyUnit
		if b.PictureSize() == (image.Point{}) && b.Picture == nil && b.Caption == "" {
			units = lineUnits(c, body.Dx(), b)
		} else {
			units = append(units, pictureUnit(c, body, b, n, headed))
		}
		if len(units) == 0 {
			continue
		}
		if len(out) > 0 && !underHeading {
			out = append(out, storyUnit{h: storyLineH(), gap: true})
		}
		out = append(out, units...)
		underHeading = b.Heading
		if !b.Heading {
			headed = 0
		}
		for _, u := range units {
			if u.keep {
				headed += u.h
			}
		}
	}
	return out
}

// lineUnits are a paragraph's or a heading's lines, a unit each.
func lineUnits(c canvas.Canvas, width int, b story.Block) []storyUnit {
	fits := c.Fits(width, StoryPx, b.Heading)
	words := text.BreakWords(b.Text, fits)
	// Every line holds at least one word, so the word count is enough lines
	// for the whole paragraph.
	most := len(strings.Fields(words))
	var out []storyUnit
	for _, line := range text.WrapWords(words, fits, most) {
		out = append(out, storyUnit{items: []storyItem{{line: line, heading: b.Heading}}, h: storyLineH(), keep: b.Heading})
	}
	return out
}

// pictureUnit is the picture of block n, centred and as large as the body's
// width allows while it fits one page with its caption and the headings above
// it, headed high, then its caption centred under it. A picture that could
// not be had leaves its caption alone.
func pictureUnit(c canvas.Canvas, body image.Rectangle, b story.Block, n, headed int) storyUnit {
	lines := text.WrapWords(b.Caption, c.Fits(body.Dx(), StoryMetaPx, false), captionLines)
	captionH := len(lines) * captionLineH()
	var u storyUnit
	room := body.Dy() - captionH - headed
	if len(lines) > 0 {
		room -= storyGap
	}
	if src := b.PictureSize(); src.X > 0 && src.Y > 0 {
		scale := math.Min(float64(body.Dx())/float64(src.X), float64(room)/float64(src.Y))
		w, h := int(float64(src.X)*scale), int(float64(src.Y)*scale)
		if w > 0 && h > 0 {
			left := body.Min.X + (body.Dx()-w)/2
			u.items = append(u.items, storyItem{block: n, box: image.Rect(left, 0, left+w, h)})
			u.h = h
			if len(lines) > 0 {
				u.h += storyGap
			}
		}
	}
	for i, line := range lines {
		u.items = append(u.items, storyItem{y: u.h + i*captionLineH(), line: line, caption: true})
	}
	u.h += captionH
	return u
}
