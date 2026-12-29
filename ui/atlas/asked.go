package atlas

import (
	"image"

	"remarkablepro-common/application/atlas"
)

// offered draws the offer to look on Wikipedia under what the search says when it finds nothing. How the
// asking goes stands beside the button where the page is wide and under it where it is not.
func (s *Sheet) offered(says string) {
	const down, under, high, to, half = 40, 24, 110, 60, 14
	found, line := s.g.Lists.Found, 1
	if s.g.Wide() {
		line = 2 // two of them stand side by side
	}
	at := found[line].Min
	s.Passage(atlas.AskWords, at.Add(image.Pt(0, down)), s.g.Room(), 1)
	button := rect(at.X, at.Y+down+under, found[line].Dx(), high)
	s.Button(button, atlas.AskLabel, false, Ask, 0)
	if says == "" {
		return
	}
	beside, room := image.Pt(at.X, button.Max.Y+to), s.g.Room()
	if s.g.Wide() {
		beside, room = image.Pt(found[line+1].Min.X, button.Min.Y+high/2+half), found[line+1].Dx()
	}
	s.Warn(says, beside, room, 1)
}

// roomOf is how much of a page the words that nothing was found take: all of it where Wikipedia is offered.
func (s *Sheet) roomOf(of atlas.Search, first image.Rectangle) int {
	if of.Ask != "" {
		return s.g.Room()
	}
	return first.Dx()
}
