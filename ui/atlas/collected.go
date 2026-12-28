package atlas

import (
	"image"

	"remarkablepro-common/ui/canvas"
)

// Page is all of a page from top down to its strip.
func (g Geometry) Page(top int) image.Rectangle {
	x, w := g.Across()
	return image.Rect(x, top, x+w, g.End())
}

// CardGap is between the cards of a collection.
const CardGap = 16

// ObjectCards are the places of the twelve objects on a page of them, over foot more pixels for
// words.
func (g Geometry) ObjectCards(foot int) []image.Rectangle {
	across, down := 4, 3
	if !g.Wide() {
		across, down = down, across
	}
	r := g.Page(PageTop)
	r.Max.Y -= foot
	return Grid(r, across, down, CardGap)
}

// ClearAll takes every choice away, on each page that has choices.
const ClearAll = "Clear all"

// Collected is a list of the objects of museums: how many there are, the place of the one last
// looked at, what is said of a list that is not of them all and what where none fits.
type Collected struct {
	Many, First int
	Said, None  string
}

// CollectedActs are what its buttons ask for: the page of choices, no choice at all.
type CollectedActs struct{ Choose, Clear Act }

// Collected draws a page of them, the one with the object last looked at where page is less than
// nought; where none fits it says so. card draws the one in place i and answers with its
// photograph.
func (p *Painter) Collected(s *Sheet, of Collected, page int, acts CollectedActs, from *Photographs, card func(r image.Rectangle, i int) Shown) {
	const (
		noneDown, noneLines = 300, 8
		saidPx, step        = AxisPx, 42
		saidLines, over     = 3, 14
	)
	if of.None != "" {
		s.Para(of.None, image.Pt(Side, noneDown), s.g.Width-Side-Side, noneLines, ReadPx, TitlePx)
		s.Pressed(s.g.Along(2), Button{Label: "Change the choices", Act: acts.Choose}, Button{Label: ClearAll, Act: acts.Clear})
		return
	}
	foot := 0
	if of.Said != "" {
		x, room := s.g.Across()
		foot = over + step*len(s.Broken(of.Said, room, saidPx, canvas.Sans))
		s.Para(of.Said, image.Pt(x, s.g.End()-foot+over+saidPx), room, saidLines, saidPx, step)
	}
	at := s.g.ObjectCards(foot)
	turn := PlaceIn(of.Many, len(at), page, of.First)
	turn.Onward = "Later"
	var photos []Shown
	for i := turn.From; i < turn.To; i++ {
		photos = append(photos, card(at[i-turn.From], i))
	}
	s.Photographs(from, true, false, photos...)
	s.Turning(turn, Button{Label: "Choose", Act: acts.Choose})
}
