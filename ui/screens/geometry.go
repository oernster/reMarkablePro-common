// Package screens holds the screens every app on the tablet shares: a menu of
// large buttons, a list of choices and a story read page by page. Geometry is
// where their parts sit in each layout; Painter draws them; the loops that
// run them are in run.go.
package screens

import (
	"image"

	"remarkablepro-common/domain/news"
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
	// StoryTitleLines is how many lines of headline the areas leave room for;
	// a longer one moves everything under it down.
	StoryTitleLines int

	// The About screen's logo (a square under the app's name) and its Back.
	AboutLogo, AboutBack image.Rectangle

	// choice is the grid of a list of at most ChoiceSlots; dense the grid of
	// a longer one.
	choice, dense choiceGrid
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

// The About screen: the app's name where a choice screen's title goes, its
// subtitle on AboutSubtitleY, the logo's square under that, the text under
// the logo and Back at the foot, the size of a story page's Back.
const (
	AboutSubtitleY     = ChoiceTitleY + aboutSubtitleStep
	aboutSubtitleStep  = 70
	aboutLogoTop       = 240
	aboutLogoLandscape = 520
	aboutLogoPortrait  = 820
)

// A choice screen: a title, then the grid filled row by row, then Back
// centred beneath it. A list longer than ChoiceSlots takes the dense grid:
// a column more, shorter rows and smaller labels, up to DenseSlots.
const (
	ChoiceTitleY   = 130
	choiceGridTop  = 200
	choiceBackDrop = 80
	// ChoiceSlots is how many choices one screen holds, Back aside; DenseSlots
	// how many the dense grid holds.
	ChoiceSlots = news.MaxChoices
	DenseSlots  = news.MaxDenseChoices
	denseH      = 150
	denseRowGap = 30
)

// Text sizes in pixels.
const (
	MenuPx        = 80
	ChoicePx      = 64
	ChoiceDensePx = 52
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
		StoryTitleLines: storyTitleLines,
		choice:          choiceGrid{columns: 2, w: 1000, h: 190, colGap: 40, rowGap: 40},
		dense:           choiceGrid{columns: 3, w: 653, h: denseH, colGap: 40, rowGap: denseRowGap},
	}
	g.Menu = stack(g.Width, g.Height, menuButtons, menuButtonW, menuButtonH, menuButtonGap)
	g.StoryBody = image.Rect(storyMargin, storyBodyTop, g.Width-storyMargin, storyBarTop-storyGap)
	g.StoryBack = Rect(storyMargin/2, storyBarTop, storyBackW, storyBarH)
	g.StoryNext = Rect(g.Width-storyMargin/2-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	g.StoryPrev = Rect(g.StoryNext.Min.X-storyGap-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	g.StoryPageCount = image.Rect(g.StoryBack.Max.X, storyBarTop, g.StoryPrev.Min.X, storyBarTop+storyBarH)
	g.about(aboutLogoLandscape)
	return g
}

func portrait(menuButtons int) Geometry {
	const margin = 24
	g := Geometry{
		Layout: surface.Portrait, Width: ShortSide, Height: LongSide,
		StoryTitleLines: storyTitleLines,
		choice:          choiceGrid{columns: 1, w: 1000, h: 160, rowGap: 30},
		dense:           choiceGrid{columns: 2, w: 740, h: denseH, colGap: 40, rowGap: denseRowGap},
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
	g.about(aboutLogoPortrait)
	return g
}

// about places the About screen's logo (side pixels square) and its Back.
func (g *Geometry) about(side int) {
	g.AboutLogo = Rect((g.Width-side)/2, aboutLogoTop, side, side)
	g.AboutBack = Rect((g.Width-storyBackW)/2, g.Height-storyMargin/2-storyBarH, storyBackW, storyBarH)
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

// Shown is how many of n choices a list screen shows: all of them up to
// DenseSlots. Back is the button after them.
func Shown(n int) int { return min(n, DenseSlots) }

// grid is the grid a list of n choices takes and the choices it holds.
func (g Geometry) grid(n int) (choiceGrid, int) {
	if n > ChoiceSlots {
		return g.dense, DenseSlots
	}
	return g.choice, ChoiceSlots
}

// ChoicePxFor is the size of the labels on a list of n choices.
func ChoicePxFor(n int) int {
	if n > ChoiceSlots {
		return ChoiceDensePx
	}
	return ChoicePx
}

// ChoiceButtons are the rectangles of n choices, at most DenseSlots, then
// Back last. Up to ChoiceSlots they take the large grid, past it the dense.
func (g Geometry) ChoiceButtons(n int) []image.Rectangle {
	c, slots := g.grid(n)
	n = Shown(n)
	rows := (slots + c.columns - 1) / c.columns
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
