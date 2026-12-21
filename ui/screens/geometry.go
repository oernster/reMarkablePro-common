// Package screens holds the screens every app on the tablet shares: a menu of
// large buttons, a list of choices and a story read page by page. Geometry is
// where their parts sit in each layout; Painter draws them; the loops that
// run them are in run.go.
package screens

import (
	"image"

	"remarkablepro-common/domain/surface"
)

// The tablet's frame in each layout, in pixels.
const (
	LongSide  = 2160
	ShortSide = 1620
)

// Outline geometry shared by every button and panel.
const (
	Radius = 18
	Pad    = 28
)

// Rect is the rectangle of size w by h at x, y.
func Rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// Geometry is where the shared screens' parts sit in one layout.
type Geometry struct {
	Layout        surface.Layout
	Width, Height int

	// Menu is the menu's buttons, top to bottom.
	Menu []image.Rectangle

	// Story page areas. StoryPageCount holds "Page n of m", between Previous
	// and Next or beside them.
	StoryBody, StoryBack, StoryPrev, StoryNext, StoryPageCount image.Rectangle

	choice choiceGrid
}

// choiceGrid is a choice screen's grid of buttons.
type choiceGrid struct {
	columns, w, h, colGap, rowGap int
}

// Story page text baselines, shared by both layouts: the title's first line,
// the published time and the note.
const (
	StoryTitleY = 110
	StoryMetaY  = 270
	StoryNoteY  = 325

	storyMargin  = 80
	storyBodyTop = 350
	storyBarH    = 160
	storyGap     = 20
	storyBackW   = 880
	storyTurnW   = 380
)

// The menu: buttons of one size stacked in the middle of the frame.
const (
	menuButtonW   = 1100
	menuButtonH   = 200
	menuButtonGap = 60
)

// A choice screen: a title, then the grid filled row by row, then Back
// centred beneath it.
const (
	ChoiceTitleY   = 130
	choiceGridTop  = 200
	choiceBackDrop = 80
	// ChoiceSlots is how many choices one screen holds, Back aside.
	ChoiceSlots = 8
)

// Text sizes in pixels.
const (
	MenuPx        = 80
	ChoicePx      = 64
	ChoiceTitlePx = 66
	StoryTitlePx  = 66
	StoryMetaPx   = 40
	StoryPx       = 52
	StoryButtonPx = 64
)

// For is the shared screens' geometry in layout l, with a menu of
// menuButtons buttons.
func For(l surface.Layout, menuButtons int) Geometry {
	if l == surface.Portrait {
		return portrait(menuButtons)
	}
	return landscape(menuButtons)
}

func landscape(menuButtons int) Geometry {
	const storyBarTop = 1420
	g := Geometry{
		Layout: surface.Landscape, Width: LongSide, Height: ShortSide,
		choice: choiceGrid{columns: 2, w: 1000, h: 190, colGap: 40, rowGap: 40},
	}
	g.Menu = stack(g.Width, g.Height, menuButtons, menuButtonW, menuButtonH, menuButtonGap)
	g.StoryBody = image.Rect(storyMargin, storyBodyTop, g.Width-storyMargin, storyBarTop-storyGap)
	g.StoryBack = Rect(storyMargin/2, storyBarTop, storyBackW, storyBarH)
	g.StoryNext = Rect(g.Width-storyMargin/2-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	g.StoryPrev = Rect(g.StoryNext.Min.X-storyGap-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	g.StoryPageCount = image.Rect(g.StoryBack.Max.X, storyBarTop, g.StoryPrev.Min.X, storyBarTop+storyBarH)
	return g
}

func portrait(menuButtons int) Geometry {
	const margin = 24
	g := Geometry{
		Layout: surface.Portrait, Width: ShortSide, Height: LongSide,
		choice: choiceGrid{columns: 1, w: 1000, h: 160, rowGap: 30},
	}
	g.Menu = stack(g.Width, g.Height, menuButtons, menuButtonW, menuButtonH, menuButtonGap)
	// Back sits beneath Previous, the page count and Next, since the three
	// do not fit one row beside it at this width.
	storyBottom := g.Height - margin
	g.StoryBack = Rect((g.Width-storyBackW)/2, storyBottom-storyBarH, storyBackW, storyBarH)
	turnTop := g.StoryBack.Min.Y - storyGap - storyBarH
	g.StoryPrev = Rect(storyMargin/2, turnTop, storyTurnW, storyBarH)
	g.StoryNext = Rect(g.Width-storyMargin/2-storyTurnW, turnTop, storyTurnW, storyBarH)
	g.StoryPageCount = image.Rect(g.StoryPrev.Max.X, turnTop, g.StoryNext.Min.X, turnTop+storyBarH)
	g.StoryBody = image.Rect(storyMargin, storyBodyTop, g.Width-storyMargin, turnTop-storyGap)
	return g
}

// stack is n buttons of one size stacked in the middle of a frame, top to
// bottom.
func stack(width, height, n, w, h, gap int) []image.Rectangle {
	left, top := (width-w)/2, (height-(n*h+(n-1)*gap))/2
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = Rect(left, top+i*(h+gap), w, h)
	}
	return out
}

// ChoiceButtons are the rectangles of n choices, at most ChoiceSlots, then
// Back last.
func (g Geometry) ChoiceButtons(n int) []image.Rectangle {
	c := g.choice
	n = min(n, ChoiceSlots)
	rows := ChoiceSlots / c.columns
	left := (g.Width - (c.columns*c.w + (c.columns-1)*c.colGap)) / 2
	out := make([]image.Rectangle, n+1)
	for i := range n {
		col, row := i%c.columns, i/c.columns
		out[i] = Rect(left+col*(c.w+c.colGap), choiceGridTop+row*(c.h+c.rowGap), c.w, c.h)
	}
	gridBottom := choiceGridTop + rows*c.h + (rows-1)*c.rowGap
	out[n] = Rect((g.Width-c.w)/2, gridBottom+choiceBackDrop, c.w, c.h)
	return out
}
