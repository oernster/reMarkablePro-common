package atlas_test

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

const (
	subject             = 1
	openThing atlas.Act = atlas.Own
)

func painter(l surface.Layout, fonts *canvas.Fonts) *atlas.Painter {
	return painterOf(atlas.For(l), fonts)
}

func painterOf(g atlas.Geometry, fonts *canvas.Fonts) *atlas.Painter {
	return atlas.New(g, fonts, screens.About{Title: "Small", Mark: image.NewRGBA(image.Rect(0, 0, 30, 30))},
		atlas.Firsts{Control: map[int]atlas.Control{subject: atlas.ToList}, Act: map[int]atlas.Act{subject: openThing}})
}

var head = words.Head{Subject: subject, Title: "Planets", Kind: "Measured", Credit: "By nobody.", Inner: true, Notes: "Notes 12"}

func over(t *testing.T, test func(atlaskit.Fit, *atlas.Painter)) {
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) { test(f, painter(l, f.Fonts)) })
}

func acts(d atlas.Drawn, of atlas.Act) (at []int) {
	for _, s := range d.Spots {
		if s.Act == of {
			at = append(at, s.At)
		}
	}
	return at
}

// many are lines of a list, more than a page of them.
func many() (rows []words.Listed) {
	const lines = 40
	for i := range lines {
		rows = append(rows, words.Listed{At: i, Name: fmt.Sprint("Planet ", i), Under: "Planets", Removable: true})
	}
	return rows
}

// The bookmarks, the search and the notes hold their words on every page, with
// nothing in them and with many; every line of a list is on one of its pages.
func TestTheListsFit(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		for _, note := range []string{"", words.NoteKept, words.NoteNotKept} {
			for _, both := range []bool{false, true} {
				f.Fits("no bookmarks", p.Bookmarks(nil, both, both, note, 0))
				var seen []int
				f.EachPage("bookmarks", func(page int) atlas.Drawn {
					d := p.Bookmarks(many(), true, both, note, page)
					seen = append(seen, acts(d, atlas.Bookmark)...)
					return d
				})
				if len(seen) != len(many()) || !slices.IsSorted(seen) {
					f.Errorf("the pages have the bookmarks %v", seen)
				}
			}
		}
		f.Fits("nothing typed", p.Find(words.Search{}, 0))
		f.Fits("nothing found", p.Find(words.Search{Typed: strings.Repeat("w", 24)}.Told(), 0))
		for _, says := range atlaskit.Coming {
			f.Fits("Wikipedia offered", p.Find(words.Search{Typed: strings.Repeat("w", 24)}.Told().Asking(func(string) string { return says }), 0))
		}
		f.EachPage("the search", func(page int) atlas.Drawn { return p.Find(words.Search{Typed: "p", Rows: many()}, page) })

		var notes []words.Written
		for _, row := range many() {
			notes = append(notes, words.Written{Name: row.Name, Sort: "Planet", Pages: "12 pages", Strokes: []ink.Stroke{
				{Points: []ink.Point{{X: 90, Y: 90}, {X: 95, Y: 95}}}, {Points: []ink.Point{{X: 100, Y: 100}, {X: 900, Y: 700}}},
			}})
		}
		f.EachPage("the notes", func(page int) atlas.Drawn { return p.Notes(notes, page) })
	})
}

// groups are figures of each shape a row can have: with a note, with a value that
// has a short form and with words that take lines of their own.
func groups() (all []words.Group) {
	const most = 6
	for i := range most {
		all = append(all, words.Group{Title: fmt.Sprint("Group ", i), Rows: []words.Row{
			words.Plain("Mass", "5.97 × 10²⁴ kg"),
			{Label: "Width", Note: "at its middle", Value: "12,756 km at the equator of it all", Short: "12,756 km"},
			words.Plain("What it is made of", "iron, oxygen, silicon, magnesium, sulfur, nickel, calcium and aluminium in that order"),
			{Label: "Moons", Note: "of those with a name of their own and an orbit that anyone has measured well enough to say where it will be", Value: "1", Short: "1"},
		}})
	}
	return all
}

// Every figure of a thing is on one of its pages, which lead back to its first; a
// page past the last shows the last.
func TestEveryFigureFits(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		of := words.Figures{Name: "Earth", Symbol: "E", Under: "The third of them", Groups: groups(), Back: "Earth", At: 3}
		f.EveryFigure(p, head, of)
		last := p.Figures(head, of, 99, "")
		if at := acts(last, openThing); !slices.Equal(at, []int{3}) {
			f.Errorf("the way back is to %v", at)
		}
		if at := acts(last, atlas.Turn); len(at) != 1 {
			f.Errorf("the last page turns to %v", at)
		}
		s, column := p.Blank(), []atlas.Column{{X: atlas.Margin, Room: atlas.SideRoom, TitleY: atlas.PageTop}}
		if n := s.PagesOf(groups()[:1], column, p.Shell().Foot(), atlas.FiguresStep); n != 1 {
			f.Errorf("one group takes %d pages", n)
		}
	})
}

// Rows stand between two baselines whatever they hold, a figure under its name
// where it cannot stand beside it.
func TestRows(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		s.Rows(groups()[0].Rows[:2], atlas.Column{X: atlas.Margin, Room: 700}, 300, 70, 900, atlas.SmallPx)
		s.Rows(nil, atlas.Column{}, 0, 0, 0, atlas.SmallPx)
		f.Fits("rows", s.Finish(head))
		s = p.Blank()
		s.Rows(groups()[0].Rows, atlas.Column{X: atlas.Margin, Room: 700}, 300, 70, 400, atlas.SmallPx)
		if len(s.Cut) == 0 {
			f.Error("rows too close to read are not told")
		}
	})
}

// Words with no room, a page that reaches its credit and controls that touch are
// told, so that a test over an atlas's data finds them.
func TestWhatDoesNotFitIsTold(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const narrow = 60
		long := "words that go on for far longer than there is room"
		tells := func(what string, draw func(s *atlas.Sheet)) {
			f.Helper()
			s := p.Head(head)
			draw(s)
			if len(s.Cut) == 0 {
				f.Errorf("%s: nothing is told", what)
			}
		}
		at, box := image.Pt(atlas.Margin, atlas.PageTop), image.Rect(atlas.Margin, atlas.PageTop, atlas.Margin+narrow, atlas.PageTop+narrow)
		tells("a line", func(s *atlas.Sheet) {
			s.Shrunk(long, at, narrow, canvas.Sans, canvas.Start, atlas.LongPx, atlas.LeastPx)
		})
		tells("a passage", func(s *atlas.Sheet) { s.Passage(long, at, 400, 1) })
		tells("a note", func(s *atlas.Sheet) { s.Note(long, at, 400, 1, atlas.AxisPx) })
		tells("a button", func(s *atlas.Sheet) { s.Press(box, openThing, 0, long, "shorter but too long") })
		tells("what came of an article", func(s *atlas.Sheet) { s.ReadIt(box.Inset(-2), "it is far too long") })
		tells("the foot", func(s *atlas.Sheet) {
			low := p.Shell().Foot()
			s.Press(screens.Rect(atlas.Margin, low, 300, 100), openThing, 0, "Go")
			s.Cut = s.Finish(head).Cut
		})
		tells("the controls", func(s *atlas.Sheet) {
			wide := atlas.Contents
			wide.Label = long + long
			s.Cut = s.Along(atlas.Contents, wide, atlas.Find).Cut
		})
	})
}

// The marks an app's pages draw with: swatches, boxes, rings and words on a colour.
func TestMarks(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s, box := p.HeadedOver("Small", "A tagline of its own"), screens.Rect(200, 300, 100, 80)
		s.Box(box, theme.Black)
		if got := s.Img.RGBAAt(box.Min.X, box.Min.Y); got != theme.Line {
			f.Errorf("a black box has the edge %v", got)
		}
		s.Ringed(box)
		if got := s.Img.RGBAAt(box.Min.X, box.Min.Y+box.Dy()/2); got != theme.White {
			f.Errorf("the ring is %v inside", got)
		}
		if x := s.Swatch(500, 400, theme.Blue, "A"); x <= 500 {
			f.Errorf("a key's words start at %d", x)
		}
		s.Haloed("Ten²³", image.Pt(800, 400), atlas.LongPx, canvas.SansBold, canvas.Middle)
		if end := s.Say("10²³", image.Pt(800, 500), atlas.LongPx, canvas.Sans, theme.Black, canvas.End); end != 800 {
			f.Errorf("words that end at 800 end at %d", end)
		}
		atlas.Cross(s.Canvas, 900, 700, 20)
		s.Press(screens.Rect(200, 500, 300, 80), openThing, 0, atlas.Opened("Open", "gold", "Au")...)
		f.Fits("marks", s.Controls(words.Head{}, atlas.Contents, atlas.GoBack))
	})
}

// The parts of the shell keep apart in both layouts.
func TestTheGeometry(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := atlas.For(l)
		if g.Wide() != (l == surface.Landscape) || g.Room()+2*atlas.Margin != g.Width {
			t.Errorf("%v: %d wide with room for %d", l, g.Width, g.Room())
		}
		if g.ListFoot() >= g.Pager.Earlier.Min.Y || g.Pager.Rest.Max.Y > g.Foot() || g.Notes.Later.Max.Y > g.Foot() {
			t.Errorf("%v: a list, its pager and the credit meet", l)
		}
		area := screens.Rect(0, 0, 1000, 600)
		left, right := atlas.Ends(area, 90)
		if left.Dx() != 90 || right.Max != area.Max || len(atlas.Rows(area, 2, 3)) != 5 {
			t.Errorf("%v: the ends are %v and %v", l, left, right)
		}
		boxes := atlas.Grid(area, 3, 2, 24)
		tiles := atlas.Tiles(boxes, 20, 160, 80)
		for i, b := range boxes {
			if !b.In(area) || !tiles[i].Art.In(b) || tiles[i].NameY <= tiles[i].Art.Max.Y {
				t.Errorf("%v: tile %d is %v", l, i, tiles[i])
			}
		}
	}
	if atlas.Read.Block() != 0 || (atlas.Own+3).Block() != atlas.Own || (2*atlas.Own+3).Block() != 2*atlas.Own {
		t.Error("an act is in the wrong block")
	}
}

// The shared screens are drawn in the layout's size, the menu's Close naming the
// app.
func TestTheSharedScreens(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		f.About(p, screens.About{Title: "Small", Credits: []screens.Credit{{Project: "Pictures", Terms: "Public domain"}}})
		v := story.View{Title: words.FiguresName, Body: []story.Block{{Text: "Planets", Heading: true}}}
		if p.StoryPages(v) != 1 {
			f.Error("one line takes more than a page")
		}
		size := p.Blank().Img.Bounds()
		for what, img := range map[string]*image.RGBA{"menu": p.Menu(p.Blank().Img), "choices": p.Choices("Which", []string{"One", "Two"}, 0), "licence": p.Licence(v, 0), "message": p.Message("Oh", "no").Frame} {
			if img.Bounds() != size {
				f.Errorf("the %s is %v", what, img.Bounds())
			}
		}
	})
}

// A line in dashes has ink and spaces in turn, on past its corners; one with no
// length or no end draws nothing and stops.
func TestDashes(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Blank()
		const y, on, off = 100, 20, 10
		s.Dashed([][2]float64{{100, y}, {145, y}, {200, y}}, 6, atlas.Dashes{On: on, Off: off}, theme.Black)
		s.Dashed(nil, 6, atlas.Dashes{On: on, Off: off}, theme.Black)
		s.Dashed([][2]float64{{100, 300}, {math.NaN(), 300}}, 6, atlas.Dashes{On: on, Off: off}, theme.Black)
		for i := range 3 {
			start := 100 + i*(on+off)
			if s.Img.RGBAAt(start+on/2, y) != theme.Black || s.Img.RGBAAt(start+on+off/2, y) != theme.White {
				f.Errorf("dash %d is not where it should be", i)
			}
		}
	})
}

// The search has the name it is given; with none it has the shared one.
func TestTheSearchIsNamed(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		shown := func(title string) []uint8 { return p.Find(words.Search{Title: title}, 0).Frame.Pix }
		if !slices.Equal(shown(""), shown(words.FindTitle)) {
			f.Errorf("a search with no name has not the shared one")
		}
		const own = "Find anything told"
		if slices.Equal(shown(own), shown("")) {
			f.Errorf("a search called %q has the shared name", own)
		}
		f.Fits("a search of its own name", p.Find(words.Search{Title: own}, 0))
	})
}
