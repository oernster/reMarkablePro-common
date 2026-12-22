package reader

import (
	"image"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

// The line under an article's title is its short description in black, else
// the note in red.
func TestALineUnderTheTitle(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const margin, barTop, menuButtons = 40, 1880, 4
	g := screens.For(surface.Portrait, menuButtons).Paged(margin, barTop, 0)
	p := screens.NewPainter(g, fonts)
	r := reading.Reading{Entry: article.Entry{Short: "Sample description"}, View: story.View{Title: "Sample", Body: []story.Block{{Text: "Words."}}}}
	l := p.LayStory(r.View)
	// inked counts the pixels of the line, those with red in them alone apart.
	inked := func(img *image.RGBA) (black, red int) {
		const tall, dark = 50, 0x40
		for y := screens.PagedUnderY - tall; y < screens.PagedUnderY; y++ {
			for x := range img.Rect.Dx() {
				c := img.RGBAAt(x, y)
				if c.G > dark || c.B > dark {
					continue
				}
				if c.R > dark {
					red++
				} else {
					black++
				}
			}
		}
		return black, red
	}
	if black, red := inked(Page(p, g, fonts, r, l, 0, "").Img); black == 0 || red > 0 {
		t.Errorf("the description has %d black pixels and %d red", black, red)
	}
	if black, red := inked(Page(p, g, fonts, r, l, 0, "Sample note").Img); black > 0 || red == 0 {
		t.Errorf("the note has %d black pixels and %d red", black, red)
	}
}
