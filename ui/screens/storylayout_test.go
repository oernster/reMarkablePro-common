package screens

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/theme"
)

// A heading is never the last thing on a page while the story goes on,
// whatever length of text stands before it; nor is one of two in a row.
func TestAHeadingIsNeverAloneAtTheFootOfAPage(t *testing.T) {
	t.Parallel()
	for l, p := range painters(t) {
		for lead := 1; lead < 40; lead++ {
			var body []story.Block
			for range lead {
				body = append(body, story.Block{Text: "One line."})
			}
			body = append(body, story.Block{Text: "Section", Heading: true}, story.Block{Text: "Part", Heading: true})
			if lead%2 == 0 {
				body = append(body, pictureOf(100, 4000, "Tall"))
			}
			body = append(body, paragraph(30))
			for n, page := range p.storyLayout(story.View{Body: body}) {
				if page[len(page)-1].heading {
					t.Errorf("%s, %d lines before: page %d ends in the heading %q", l, lead, n, page[len(page)-1].line)
				}
				for _, it := range page {
					if height(it) > p.g.StoryBody.Dy() {
						t.Errorf("%s, %d lines before: page %d runs to %d past the body's %d", l, lead, n, height(it), p.g.StoryBody.Dy())
					}
				}
			}
		}
	}
}

// A paragraph sits straight under its heading; a gap parts the heading from
// what is above it.
func TestAHeadingSitsOnItsParagraph(t *testing.T) {
	t.Parallel()
	for l, p := range painters(t) {
		page := p.storyLayout(story.View{Body: []story.Block{{Text: "Before."}, {Text: "Head", Heading: true}, {Text: "After."}}})[0]
		if page[1].y != 2*storyLineH() || page[2].y != 3*storyLineH() || !page[1].heading || page[2].heading {
			t.Errorf("%s: %+v", l, page)
		}
	}
}

// A picture still being fetched holds its place: once it arrives the pages
// are the same; only the page showing it changes.
func TestAPictureOnItsWayKeepsItsPlace(t *testing.T) {
	t.Parallel()
	red := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := range 300 {
		for x := range 400 {
			red.Set(x, y, theme.Red)
		}
	}
	waiting := story.View{Title: "T", Body: []story.Block{paragraph(200), {Size: image.Pt(400, 300), Caption: "Red"}}}
	arrived := story.View{Title: "T", Body: []story.Block{waiting.Body[0], {Picture: red, Caption: "Red"}}}
	for l, p := range painters(t) {
		laid := p.LayStory(waiting)
		if laid.Pages() != p.StoryPages(arrived) {
			t.Fatalf("%s: %d pages waiting, %d arrived", l, laid.Pages(), p.StoryPages(arrived))
		}
		last := laid.Pages() - 1
		if !laid.Holds(last, 1) || laid.Holds(0, 1) || laid.Holds(last, 0) || laid.Holds(-1, 1) || laid.Holds(last+1, 1) {
			t.Errorf("%s: the picture is not said to be on page %d alone", l, last)
		}
		before, after := p.LaidStory(waiting, laid, last, BackLabel), p.LaidStory(arrived, laid, last, BackLabel)
		if string(after.Pix) != string(p.Story(arrived, last, BackLabel).Pix) {
			t.Errorf("%s: the page laid out before the picture came differs from one laid out after", l)
		}
		if string(before.Pix) == string(after.Pix) {
			t.Errorf("%s: the picture did not show", l)
		}
	}
}

func TestTheFaultScreenSaysWhatWentWrong(t *testing.T) {
	t.Parallel()
	for l, p := range painters(t) {
		menu := Rect(p.g.Width-120, p.g.Height-120, 96, 76)
		short, long := p.Fault("Trouble", "Short.", menu), p.Fault("Trouble", strings.Repeat("Longer. ", 60), menu)
		if string(short.Pix) == string(long.Pix) {
			t.Errorf("%s: the detail is not drawn", l)
		}
		if short.RGBAAt(menu.Min.X+menu.Dx()/2, menu.Min.Y+menu.Dy()/2) != theme.Black {
			t.Errorf("%s: no menu button", l)
		}
	}
}

// A headline takes the lines the geometry leaves room for before it moves
// the page down, a line at a time.
func TestAHeadlineMovesThePageOnlyPastItsRoom(t *testing.T) {
	t.Parallel()
	for l, p := range painters(t) {
		for room := 1; room <= storyTitleMaxLines; room++ {
			g := p.g
			g.StoryTitleLines = room
			tall := *p
			tall.g = g
			got := tall.LayStory(story.View{Title: strings.Repeat("Headline ", 200)}).Down()
			if want := (storyTitleMaxLines - room) * lineH(StoryTitlePx); got != want {
				t.Errorf("%s, room for %d: moved %d, want %d", l, room, got, want)
			}
		}
	}
}
