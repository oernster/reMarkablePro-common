package screens

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"

	"remarkablepro-common/domain/text"
)

func painters(t *testing.T) map[surface.Layout]*Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	out := map[surface.Layout]*Painter{}
	for l, g := range layouts(menuSizes[0]) {
		out[l] = NewPainter(g, fonts)
	}
	return out
}

func paragraph(words int) story.Block {
	return story.Block{Text: strings.TrimSpace(strings.Repeat("words of sample text ", words))}
}

func pictureOf(w, h int, caption string) story.Block {
	return story.Block{Picture: image.NewRGBA(image.Rect(0, 0, w, h)), Caption: caption}
}

// height is how far down the body an item reaches.
func height(it storyItem) int {
	switch {
	case !it.box.Empty():
		return it.y + it.box.Dy()
	case it.caption:
		return it.y + captionLineH()
	}
	return it.y + storyLineH()
}

func TestPicturesFitTheirPageWholeAndInPlace(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("A caption long enough to wrap onto a second line of its own. ", 8)
	v := story.View{Body: []story.Block{
		pictureOf(1024, 1024, "A square picture"), paragraph(60), pictureOf(976, 549, long),
		paragraph(200), pictureOf(100, 4000, ""), pictureOf(4000, 100, "Wide"),
	}}
	for l, p := range painters(t) {
		body := p.g.StoryBody
		pictures, lastBottom := 0, 0
		for n, page := range p.storyLayout(v) {
			for i, it := range page {
				if it.y < 0 || height(it) > body.Dy() {
					t.Errorf("%s page %d: item %d runs from %d to %d, outside the body's %d", l, n, i, it.y, height(it), body.Dy())
				}
				if it.box.Empty() {
					continue
				}
				pictures++
				if it.box.Min.X < body.Min.X || it.box.Max.X > body.Max.X || (body.Min.X+body.Max.X)/2-(it.box.Min.X+it.box.Max.X)/2 > 1 {
					t.Errorf("%s: picture %v not centred inside the body %v", l, it.box, body)
				}
				src := v.Body[it.block].Picture.Bounds()
				if it.box.Dx() != body.Dx() && height(it) < body.Dy()-captionLines*captionLineH()-storyGap {
					t.Errorf("%s: picture %v neither fills the width nor reaches its room", l, it.box)
				}
				if ratio, want := float64(it.box.Dx())/float64(it.box.Dy()), float64(src.Dx())/float64(src.Dy()); ratio/want > 1.02 || want/ratio > 1.02 {
					t.Errorf("%s: picture %v drawn %v, out of shape", l, src, it.box)
				}
				if i+1 < len(page) && page[i+1].caption && page[i+1].y < height(it) {
					t.Errorf("%s: caption at %d overlaps its picture ending at %d", l, page[i+1].y, height(it))
				}
				lastBottom = height(it)
			}
		}
		if pictures != 4 || lastBottom == 0 {
			t.Errorf("%s: %d pictures laid out, want 4", l, pictures)
		}
	}
}

func TestACaptionIsCutToItsLines(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("caption words ", 200)
	for l, p := range painters(t) {
		lines := 0
		for _, it := range p.storyLayout(story.View{Body: []story.Block{pictureOf(10, 10, long)}})[0] {
			if it.caption {
				lines++
			}
		}
		if lines != captionLines {
			t.Errorf("%s: %d caption lines, want %d", l, lines, captionLines)
		}
	}
}

func TestAPictureThatCouldNotBeHadLeavesItsCaption(t *testing.T) {
	t.Parallel()
	v := story.View{Body: []story.Block{{Text: "Before."}, {Caption: "Lost picture"}, {}, {Text: "After."}}}
	for l, p := range painters(t) {
		page := p.storyLayout(v)[0]
		var got []string
		for _, it := range page {
			if !it.box.Empty() {
				t.Errorf("%s: a picture drawn with none to draw", l)
			}
			got = append(got, it.line)
		}
		// The empty block adds nothing, not even a gap: two gaps in all.
		if want := []string{"Before.", "Lost picture", "After."}; strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s: lines %q, want %q", l, got, want)
		}
		if page[1].y != storyLineH()*2 || page[2].y != page[1].y+captionLineH()+storyLineH() {
			t.Errorf("%s: blocks at %d and %d, want a line's gap before each", l, page[1].y, page[2].y)
		}
	}
}

func TestAnEmptyPictureIsSkippedAndAnEmptyStoryHasOnePage(t *testing.T) {
	t.Parallel()
	for l, p := range painters(t) {
		if n := p.StoryPages(story.View{}); n != 1 {
			t.Errorf("%s: an empty story has %d pages", l, n)
		}
		page := p.storyLayout(story.View{Body: []story.Block{pictureOf(0, 0, "Zero")}})[0]
		if len(page) != 1 || !page[0].box.Empty() || page[0].y != 0 {
			t.Errorf("%s: a picture with no pixels gave %+v", l, page)
		}
	}
}

// titleNeeding is a headline of sample words that takes exactly n lines.
func titleNeeding(t *testing.T, p *Painter, n int) string {
	t.Helper()
	c := p.frame()
	for words := 1; words < 200; words++ {
		title := strings.TrimSpace(strings.Repeat("headline ", words))
		if lines, _ := p.storyTitle(c, title); len(lines) == n && !strings.HasSuffix(lines[n-1], text.Ellipsis) {
			if full, _ := p.storyTitle(c, title+" more words still"); len(full) >= n {
				return title
			}
		}
	}
	t.Fatalf("no title takes %d lines", n)
	return ""
}

func TestALongHeadlineIsShownWholeAndMovesThePageDown(t *testing.T) {
	t.Parallel()
	for l, p := range painters(t) {
		c := p.frame()
		title := titleNeeding(t, p, storyTitleLines+1)
		lines, down := p.storyTitle(c, title)
		if strings.Join(lines, " ") != title {
			t.Errorf("%s: headline drawn as %q, want all of %q", l, lines, title)
		}
		if body := p.storyBody(c, story.View{Title: title}); down != lineH(StoryTitlePx) || body.Min.Y != p.g.StoryBody.Min.Y+down || body.Max != p.g.StoryBody.Max {
			t.Errorf("%s: a third headline line moved the body to %v (down %d)", l, body, down)
		}
		if _, d := p.storyTitle(c, "Short"); d != 0 {
			t.Errorf("%s: a short headline moved the page %d", l, d)
		}
		huge, _ := p.storyTitle(c, strings.Repeat("headline ", 500))
		if len(huge) != storyTitleMaxLines || !strings.HasSuffix(huge[len(huge)-1], text.Ellipsis) {
			t.Errorf("%s: a huge headline took %d lines, want %d ending in an ellipsis", l, len(huge), storyTitleMaxLines)
		}
	}
}

func TestAPageWithAPictureIsDrawn(t *testing.T) {
	t.Parallel()
	red := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range red.Pix {
		red.Pix[i] = 0xff
		if i%4 == 1 || i%4 == 2 {
			red.Pix[i] = 0
		}
	}
	for l, p := range painters(t) {
		img := p.Story(story.View{Title: "T", Body: []story.Block{{Picture: red, Caption: "Red"}}}, 0, BackLabel)
		it := p.storyLayout(story.View{Body: []story.Block{{Picture: red}}})[0][0]
		centre := it.box.Add(image.Pt(0, p.g.StoryBody.Min.Y)).Min.Add(it.box.Size().Div(2))
		if c := img.RGBAAt(centre.X, centre.Y); c.R != 0xff || c.G != 0 {
			t.Errorf("%s: the picture's centre is %v, want red", l, c)
		}
	}
}
