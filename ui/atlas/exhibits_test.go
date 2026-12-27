package atlas_test

import (
	"image"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// blackIn counts the black dots of a part of a frame.
func blackIn(img *image.RGBA, r image.Rectangle) (n int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) == theme.Black {
				n++
			}
		}
	}
	return n
}

// An object's card has all its words whatever their length; the longer they are, the less they
// leave its photograph. A name of many lines gives way to what is before its colon.
func TestAnExhibit(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		card := image.Rect(100, 200, 590, 600)
		of := words.Exhibit{Name: "Inkwell", Short: "Inkwell", Date: "1903", Museum: "Rijksmuseum"}
		left := func(what string, change func(*words.Exhibit)) int {
			s, c := p.Head(head), of
			change(&c)
			photo := s.Exhibit(card, c)
			f.Fits(what, s.Finish(head))
			if !photo.In(card) || photo.Empty() {
				f.Errorf("%s leaves %v", what, photo)
			}
			return photo.Dy()
		}
		plain := left("a short card", func(*words.Exhibit) {})
		notice := left("a notice beside the date", func(c *words.Exhibit) { c.Notice = "Replica" })
		if notice != plain {
			f.Errorf("a notice beside the date takes %d", plain-notice)
		}
		for what, change := range map[string]func(*words.Exhibit){
			"a name on two lines": func(c *words.Exhibit) { c.Name = "Inkstand owned by the Terrell family" },
			"a museum on two":     func(c *words.Exhibit) { c.Museum = "National Museum of African American History and Culture" },
			"a date on two":       func(c *words.Exhibit) { c.Date = "mid-19th century; mid 19th century; 19th century" },
			"a notice over it":    func(c *words.Exhibit) { c.Notice, c.Date = "Reconstruction", "late 19th or early 20th c." },
			"a name in short": func(c *words.Exhibit) {
				c.Name, c.Short = strings.Repeat("Tablet of barley: ", 9), "Tablet of barley and of wheat with a seal"
			},
			"no shorter name": func(c *words.Exhibit) { c.Name = strings.Repeat("Tablet of barley ", 6); c.Short = c.Name },
		} {
			if got := left(what, change); got >= plain {
				f.Errorf("%s leaves the photograph %d of %d", what, got, plain)
			}
		}
	})
}

// The bold name of a card keeps its air to the edge on both sides, however long it is.
func TestANameKeepsItsAir(t *testing.T) {
	const edge, air = 4, 14
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		for wide := 300; wide < 340; wide++ { // where the name is shrunk to its room
			s, card := p.Head(head), image.Rect(100, 200, 100+wide, 600)
			s.Exhibit(card, words.Exhibit{Name: "Wwwwwwwww", Short: "Wwwwwwwww"})
			d := s.Finish(head)
			inside := card.Inset(edge)
			left, right := inside, inside
			left.Max.X, right.Min.X = card.Min.X+air, card.Max.X-air
			if n := blackIn(d.Frame, left) + blackIn(d.Frame, right); n > 0 {
				f.Errorf("in a card %d wide the name has %d dots in its air", wide, n)
			}
		}
	})
}

// The word for what is no original is white on black; none takes no room.
func TestANotice(t *testing.T) {
	over(t, func(_ atlaskit.Fit, p *atlas.Painter) {
		s := p.Blank()
		if s.NoticeWide("") != 0 {
			t.Error("no word takes room")
		}
		s.Notice("Model", image.Pt(100, 300))
		box := image.Rect(100, 272, 100+s.NoticeWide("Model"), 306)
		if n, all := blackIn(s.Img, box), box.Dx()*box.Dy(); n < all/2 || n == all {
			t.Errorf("%d of %d are black", n, all)
		}
	})
}

// Each fact stands under the last, one whose value takes more lines pushing the next down.
func TestFacts(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		at := atlas.Column{X: 100, Room: 1000, TitleY: 200}
		end := func(value string) int {
			s := p.Head(head)
			rows := []words.Row{words.Plain("Ink", value), words.Plain("Written on", "paper")}
			y := s.Facts(rows, at, 300, 24)
			if tall := s.FactsTall(rows, at, 300, 24); y != at.TitleY+tall {
				f.Errorf("they end at %d and are %d tall", y, tall)
			}
			f.Fits("facts", s.Finish(head))
			return y
		}
		if one, two := end("soot"), end(strings.Repeat("iron gall ink ", 5)); one <= at.TitleY || two <= one {
			f.Errorf("the next stands at %d, then at %d", one, two)
		}
	})
}
