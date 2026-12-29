package screens

import (
	"image"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// The corner menu: a panel of rows over the lower right corner of a page.
const (
	menuW, menuRow, menuOff = 660, 120, 24
	menuIn, menuCorner      = 50, 10
	menuRule                = 3
	menuEdge                = 2 * ButtonEdge
	// MenuPx is the size of its labels.
	MenuPx = 44
	// MenuRoom is how wide a label may be.
	MenuRoom = menuW - 2*menuIn
)

// MenuRows are where n of the menu's buttons sit on a page of a size, top to bottom.
func MenuRows(page image.Point, n int) []image.Rectangle {
	x, y := page.X-menuW-menuOff, page.Y-menuRow*n-menuOff
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = Rect(x, y+i*menuRow, menuW, menuRow)
	}
	return out
}

// Menu draws the menu on the page it opens over, a row per label.
func (p *Painter) Menu(under *image.RGBA, labels []string) *image.RGBA {
	c := canvas.Over(p.fonts, under)
	rows := MenuRows(under.Bounds().Size(), len(labels))
	c.Panel(rows[0].Union(rows[len(rows)-1]), menuCorner, menuEdge, theme.White, theme.Black)
	for i, r := range rows {
		if i > 0 {
			c.Fill(image.Rect(r.Min.X, r.Min.Y-menuRule/2, r.Max.X, r.Min.Y-menuRule/2+menuRule), theme.Black)
		}
		c.StyledText(labels[i], r.Min.X+menuIn, r.Min.Y+menuRow/2+LabelDrop(MenuPx), MenuPx, canvas.SansBold, theme.Black, canvas.Start)
	}
	return under
}

// Showing remembers the page showing, for the menu to open over. An app shows each of its
// pages through it.
type Showing struct {
	frame *image.RGBA
	held  bool // what is drawn is for the menu, which shows it
}

// Show shows a page on the session's screen.
func (o *Showing) Show(s Session, frame *image.RGBA) {
	o.frame = frame
	if !o.held {
		s.Show(frame)
	}
}

// Over is a session whose menu opens over a page.
type Over func(Session) Session

// Over is the menu over the page showing. draw shows that page again, for a tablet turned
// while the menu is open.
func (o *Showing) Over(draw func()) Over {
	return func(s Session) Session {
		s.Under = func() *image.RGBA {
			g := s.Drawer().Shared()
			if o.frame == nil || o.frame.Rect.Size() != image.Pt(g.Width, g.Height) {
				o.held = true
				defer func() { o.held = false }()
				draw()
			}
			page := *o.frame
			page.Pix = slices.Clone(page.Pix)
			return &page
		}
		return s
	}
}
