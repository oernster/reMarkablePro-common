package reader

import (
	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Page draws a page of an article laid out by p on a Paged geometry g: its
// short description under its title, else note. The canvas answered is for an
// app to add its own parts to.
func Page(p *screens.Painter, g screens.Geometry, fonts *canvas.Fonts, r reading.Reading, l screens.StoryLayout, page int, note string) canvas.Canvas {
	c := canvas.Over(fonts, p.LaidStory(r.View, l, page, screens.BackLabel))
	x, y, room := g.StoryBody.Min.X, screens.PagedUnderY+l.Down(), g.StoryBody.Dx()
	if note != "" {
		screens.Note(c, note, x, y, room, canvas.Start)
		return c
	}
	short := text.FitWords(r.Short, c.StyledFits(room, screens.StoryPx, canvas.SerifItalic))
	c.StyledText(short, x, y, screens.StoryPx, canvas.SerifItalic, theme.Black, canvas.Start)
	return c
}
