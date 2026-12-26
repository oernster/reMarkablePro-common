package writing

import (
	"image"
	"math"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/screens"
)

// The tools along the top of a page, left to right.
const (
	BarDone = iota
	BarPen
	BarHighlighter
	BarEraser
	BarSelect
	BarUndo
	BarRedo
	BarLayers
	BarPaper
	BarTools
)

const (
	barHeight  = 150
	bookFootH  = 120
	bookFootIn = 16 // from the foot's rule to its buttons
)

// margin is the empty edge at each side.
const margin = 40

// Type sizes in pixels: readPx for what is read, captionPx for the words
// beneath a tool or a colour. readStep is from one line to the next.
const (
	readPx    = screens.StoryPx
	readStep  = 62
	captionPx = 30
)

// Sheet is where handwriting sits on the screen.
type Sheet struct {
	Area image.Rectangle
	// Scale is how many pixels a unit of the page takes; Lower is the first
	// unit down the page that its lower half shows, 0 when all of it shows.
	Scale, Lower float64
}

// Geometry is where a page of handwriting sits on a screen: the whole of it
// upright, a half at a time on its side.
type Geometry struct {
	Sheet
	Width, Height int
	Bar           []image.Rectangle
	Foot          image.Rectangle
	// Panel is the box a tool's choices are in, as tall as it may be; Note
	// the line that says something is wrong.
	Panel, Note image.Rectangle
	// Paste is the button that puts what was copied on the page.
	Paste image.Rectangle
	// Buttons is the row along the foot, which stops short of Menu.
	Buttons, Menu image.Rectangle
	// Strip is what an app has of its own between the tools and the paper; empty for none.
	Strip image.Rectangle
	// Tall is how many units the page is tall and First how far down its first line is.
	Tall, First float64
}

// For is the geometry on a screen of g whose corner menu is at menu.
func For(g screens.Geometry, menu image.Rectangle) Geometry {
	const noteHeight, pasteWide, pasteTall, buttonTall = 90, 300, 100, 88
	n := Geometry{Width: g.Width, Height: g.Height, Menu: menu, Tall: ink.Height, First: firstRow}
	each := func(i int) int { return margin + i*n.room()/BarTools }
	for i := range BarTools {
		n.Bar = append(n.Bar, image.Rect(each(i), 0, each(i+1), barHeight))
	}
	n.Area = image.Rect(0, barHeight, g.Width, g.Height-bookFootH)
	n.Foot = image.Rect(0, n.Area.Max.Y, g.Width, g.Height)
	n.Scale = float64(g.Width) / ink.Width
	n.Lower = n.lower()
	n.Panel = image.Rect(margin, barHeight+bookFootIn, n.right(), n.Area.Max.Y-bookFootIn)
	n.Note = screens.Rect(margin, barHeight+bookFootIn, n.room(), noteHeight)
	n.Paste = screens.Rect((g.Width-pasteWide)/2, n.Area.Max.Y-bookFootIn-pasteTall, pasteWide, pasteTall)
	n.Buttons = image.Rect(margin, n.Foot.Min.Y+bookFootIn, menu.Min.X-screens.MenuMargin, n.Foot.Min.Y+bookFootIn+buttonTall)
	return n
}

// Under is g with a strip of an app's own, tall pixels high, between the tools and the paper.
// The page is then page units tall with its first line first units down; it has no title,
// since the strip says what it is of.
func (g Geometry) Under(tall int, page, first float64) Geometry {
	down := image.Pt(0, tall)
	g.Strip = image.Rect(0, g.Area.Min.Y, g.Width, g.Area.Min.Y+tall)
	g.Area.Min.Y += tall
	g.Panel.Min.Y += tall
	g.Note = g.Note.Add(down)
	g.Tall, g.First = page, first
	g.Lower = g.lower()
	return g
}

// lower is the first unit that the lower half of the page shows.
func (g Geometry) lower() float64 { return max(0, g.Tall-float64(g.Area.Dy())/g.Scale) }

// Lines are where the page's lines are from one height of it to another.
func (g Geometry) Lines(from, to float64) []float64 { return rows(g.First, rowStep, from, to) }

func (g Geometry) right() int { return g.Width - margin }
func (g Geometry) room() int  { return g.Width - margin - margin }

// top is the first unit down the page that shows.
func (n Sheet) top(lower bool) float64 {
	if lower {
		return n.Lower
	}
	return 0
}

// Shown is the part of the page that shows.
func (n Sheet) Shown(lower bool) ink.Box {
	from, to := n.OnPage(n.Area.Min, lower), n.OnPage(n.Area.Max, lower)
	return ink.Box{X0: from.X, Y0: from.Y, X1: to.X, Y1: to.Y}
}

// OnPage is where on the page a pixel is.
func (n Sheet) OnPage(p image.Point, lower bool) ink.Point {
	return ink.Point{X: float64(p.X-n.Area.Min.X) / n.Scale, Y: float64(p.Y-n.Area.Min.Y)/n.Scale + n.top(lower)}
}

// OnScreen is where a point of the page is on the screen, its width in pixels.
func (n Sheet) OnScreen(p ink.Point, lower bool) ink.Point {
	return ink.Point{X: float64(n.Area.Min.X) + p.X*n.Scale, Y: float64(n.Area.Min.Y) + (p.Y-n.top(lower))*n.Scale, W: p.W * n.Scale}
}

// Pixels are those an area of the page takes, as far as it shows.
func (n Sheet) Pixels(b ink.Box, lower bool) image.Rectangle {
	if b.Empty() {
		return image.Rectangle{}
	}
	from, to := n.OnScreen(ink.Point{X: b.X0, Y: b.Y0}, lower), n.OnScreen(ink.Point{X: b.X1, Y: b.Y1}, lower)
	return image.Rect(int(math.Floor(from.X)), int(math.Floor(from.Y)), int(math.Ceil(to.X)), int(math.Ceil(to.Y))).Intersect(n.Area)
}
