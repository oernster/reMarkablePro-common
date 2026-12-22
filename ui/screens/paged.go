package screens

import "image"

// A page of an article or a list with the controls along its foot: a title on
// one line at StoryTitleY, a line under it on PagedUnderY, then the body down
// to the buttons that turn its pages.
const (
	PagedUnderY   = 194
	pagedBodyTop  = 226
	pagedBarH     = 110
	pagedBarGap   = 20
	pagedBackW    = 260
	pagedTurnW    = 350
	pagedTitleMax = 1 // lines of title
)

// Paged is g with its story page taking the width between margins and the
// buttons that turn it on the row from barTop. beside squares of the row's
// height are left free after Back.
func (g Geometry) Paged(margin, barTop, beside int) Geometry {
	right := g.Width - margin
	g.StoryTitleLines = pagedTitleMax
	g.StoryBody = image.Rect(margin, pagedBodyTop, right, barTop-pagedBarGap)
	g.StoryBack = Rect(margin, barTop, pagedBackW, pagedBarH)
	g.StoryNext = Rect(right-pagedTurnW, barTop, pagedTurnW, pagedBarH)
	g.StoryPrev = Rect(g.StoryNext.Min.X-pagedBarGap-pagedTurnW, barTop, pagedTurnW, pagedBarH)
	g.StoryPageCount = image.Rect(g.StoryBack.Max.X, barTop, g.StoryPrev.Min.X, barTop+pagedBarH)
	if beside > 0 {
		g.StoryPageCount.Min.X = g.BesideBack(beside - 1).Max.X
	}
	return g
}

// BesideBack is the square of number i in the row after Back on a Paged
// screen.
func (g Geometry) BesideBack(i int) image.Rectangle {
	b := g.StoryBack
	return Rect(b.Max.X+pagedBarGap+i*(b.Dy()+pagedBarGap), b.Min.Y, b.Dy(), b.Dy())
}

// Pages is how many pages n entries take at per a page, at least one.
func Pages(n, per int) int { return max(1, (n+per-1)/per) }

// OnPage are the places among n entries that page shows at per a page, from
// and up to.
func OnPage(n, per, page int) (from, to int) {
	from = min(page*per, n)
	return from, min(from+per, n)
}
