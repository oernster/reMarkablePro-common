package atlas_test

import (
	"errors"
	"image"
	"slices"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// The strip's buttons stand side by side over the credit, between its arrows where it has
// them; a page's parts end over them.
func TestTheStrip(t *testing.T) {
	t.Parallel()
	const most = 4
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := atlas.For(l)
		x, w := g.Across()
		if len(g.Along(0)) != 0 {
			t.Errorf("%v: no buttons have a place", l)
		}
		for n := 1; n <= most; n++ {
			earlier, later, strip := g.Stepped(n)
			for _, row := range [][]image.Rectangle{g.Along(n), slices.Concat([]image.Rectangle{earlier}, strip, []image.Rectangle{later})} {
				for i, r := range row {
					if r.Min.X < x || r.Max.X > x+w || r.Min.Y <= g.End() || r.Max.Y > g.Foot() || (i > 0 && r.Min.X <= row[i-1].Max.X) {
						t.Errorf("%v: button %d of %d is at %v", l, i, len(row), r)
					}
				}
			}
			if len(strip) != n {
				t.Errorf("%v: %d buttons between the arrows, not %d", l, len(strip), n)
			}
		}
	}
}

// A list opens on the page that has what was chosen, never past its last.
func TestPlaceIn(t *testing.T) {
	t.Parallel()
	const lines, each = 25, 10
	for _, c := range []struct {
		page, chosen int
		want         atlas.Place
	}{
		{-1, 12, atlas.Place{Page: 1, Pages: 3, From: 10, To: 20}},
		{0, 12, atlas.Place{Page: 0, Pages: 3, From: 0, To: 10}},
		{9, 0, atlas.Place{Page: 2, Pages: 3, From: 20, To: 25}},
	} {
		if got := atlas.PlaceIn(lines, each, c.page, c.chosen); got != c.want {
			t.Errorf("page %d with %d chosen is %v", c.page, c.chosen, got)
		}
	}
}

// Every page of a list turns to the one before and the one after, round its ends; one page
// has only the list's own button.
func TestTurning(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		own := atlas.Button{Label: "Rank by a figure", Act: openThing, At: 7}
		for _, c := range []struct {
			lines, page int
			turns       []int
		}{{10, 0, nil}, {30, 0, []int{2, 1}}, {30, 1, []int{0, 2}}, {30, 2, []int{1, 0}}} {
			s := p.Head(head)
			s.Turning(atlas.PlaceIn(c.lines, 10, c.page, 0), own)
			d := s.Finish(head)
			f.Fits("a list", d)
			if at := acts(d, atlas.Turn); !slices.Equal(at, c.turns) || !slices.Equal(acts(d, openThing), []int{7}) {
				f.Errorf("page %d of %d lines turns to %v", c.page, c.lines, at)
			}
		}
		s := p.Head(head)
		later := atlas.PlaceIn(30, 10, 1, 0)
		later.Onward = "Later"
		own.On = true
		s.Turning(later, own)
		d := s.Finish(head)
		f.Fits("a list through time", d)
		if at := p.Shell().Along(4)[1]; d.Frame.RGBAAt(at.Min.X+20, at.Min.Y+20) != theme.Black {
			f.Errorf("the button of what shows is not white on black")
		}
		s = p.Head(head)
		s.Turning(atlas.PlaceIn(1, 10, 0, 0))
		f.Fits("a list with no button", s.Finish(head))
	})
}

// A button that leads nowhere now is drawn and does not answer; the one beside it does.
func TestAnIdleButton(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		s.Pressed(p.Shell().Along(2), atlas.Button{Label: "Closer", Act: openThing, At: 1, Idle: true}, atlas.Button{Label: "Wider", Act: openThing, At: 2})
		d := s.Finish(head)
		f.Fits("the buttons", d)
		if at := acts(d, openThing); !slices.Equal(at, []int{2}) {
			f.Errorf("%v answer", at)
		}
	})
}

// A thing with no article has its own buttons alone between the arrows.
func TestBetween(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		at := s.Between(2)
		s.Pressed(at, atlas.Button{Label: "Compare", Act: openThing, At: 1}, atlas.Button{Label: "All its figures", Act: openThing, At: 2})
		d := s.Finish(head)
		f.Fits("a thing", d)
		if len(at) != 2 || at[0].Dx() != at[1].Dx() || !slices.Equal(acts(d, atlas.Move), []int{-1, 1}) || !slices.Equal(acts(d, openThing), []int{1, 2}) {
			f.Errorf("it answers %v", d.Spots)
		}
	})
}

// A thing's page goes to those before and after it and to its article.
func TestStepped(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		for _, says := range []string{"", "The article could not be fetched"} {
			s := p.Head(head)
			s.Stepped([]atlas.Button{{Label: "All its figures", Act: openThing}, {Label: "Compare", Act: openThing, At: 1}}, says)
			d := s.Finish(head)
			f.Fits("a thing", d)
			if !slices.Equal(acts(d, atlas.Move), []int{-1, 1}) || len(acts(d, atlas.Read)) != 1 || !slices.Equal(acts(d, openThing), []int{0, 1}) {
				f.Errorf("it answers %v", d.Spots)
			}
		}
	})
}

// The foot of a page has its article, else its own buttons, else its sources; it always goes to
// those before and after it.
func TestFooted(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		own := []atlas.Button{{Label: "Compare", Act: openThing}}
		for _, c := range []struct {
			own                  []atlas.Button
			article              bool
			reads, opens, behind int
		}{{own, true, 1, 1, 0}, {own, false, 0, 1, 0}, {nil, true, 1, 0, 0}, {nil, false, 0, 0, 1}} {
			s := p.Head(head)
			s.Footed(c.own, c.article, "")
			d := s.Finish(head)
			f.Fits("a page", d)
			if !slices.Equal(acts(d, atlas.Move), []int{-1, 1}) || len(acts(d, atlas.Read)) != c.reads || len(acts(d, openThing)) != c.opens || len(acts(d, atlas.Behind)) != c.behind {
				f.Errorf("%d buttons, an article %v: it answers %v", len(c.own), c.article, d.Spots)
			}
		}
	})
}

// A label with no room on one line has two; one that is on is white on black and tells when
// it is cut.
func TestChoice(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const label = "Fourteen lattices in all"
		narrow := screens.Rect(200, 300, 260, 96)
		s := p.Blank()
		s.Choice(narrow, label, false, openThing, 0)
		if len(s.Cut) > 0 || s.Img.RGBAAt(narrow.Min.X+20, narrow.Min.Y+20) != theme.White {
			f.Errorf("two lines are cut: %v", s.Cut)
		}
		s.Choice(narrow, label, true, openThing, 0)
		if len(s.Cut) != 1 || s.Img.RGBAAt(narrow.Min.X+narrow.Dx()/2, narrow.Min.Y+8) != theme.Black {
			f.Errorf("the one that is on: %v", s.Cut)
		}
	})
}

// Words go on two lines where one is too short, broken after a hyphen where they must be.
func TestInTwo(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		at := image.Pt(400, 400)
		cut := func(words string, room int) bool {
			s := p.Blank()
			s.InTwo(words, at, room, atlas.LabelPx, canvas.SansBold, canvas.Middle)
			return len(s.Cut) > 0
		}
		if cut("Brie", 300) || cut("Lab-grown corundum", 200) || cut("Orthoclase-microcline", 200) {
			f.Error("words that have room are cut")
		}
		if !cut("words that go on for far longer than there is room", 200) {
			f.Error("words with no room are not told")
		}
	})
}

// Passages end over their foot: all that must stand there, then as many more as have room.
func TestPassages(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const foot = 700
		said := strings.Repeat("Some words that are said of a thing. ", 8)
		for _, must := range []int{0, 1, 3, 30} {
			s := p.Head(head)
			s.Passages(slices.Repeat([]string{strings.TrimSpace(said)}, 30), must, atlas.Passage{Column: atlas.Column{X: 60, Room: 900, TitleY: 200}, Foot: foot, Px: atlas.LabelPx})
			under := s.Img.SubImage(image.Rect(0, foot+1, 1000, foot+200)).(*image.RGBA)
			if len(s.Cut) > 0 || inked(under) || !inked(s.Img.SubImage(image.Rect(0, foot-100, 1000, foot)).(*image.RGBA)) {
				f.Errorf("%d that must stand there do not fill their place: %v", must, s.Cut)
			}
		}
		s := p.Blank()
		s.Passages(nil, 1, atlas.Passage{})
		if inked(s.Img) {
			f.Error("no passages have ink")
		}
	})
}

func inked(img *image.RGBA) bool {
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.RGBAAt(x, y) != theme.White {
				return true
			}
		}
	}
	return false
}

// A word longer than its room is broken before a bracket or after a comma, else where the
// room ends; nothing of it is lost.
func TestParted(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const room, px = 300, atlas.SmallPx
		s := p.Blank()
		for _, said := range []string{"Ca₂(Mg,Fe)₅(Si₈O₂₂)(OH,F)₂", strings.Repeat("m", 40), "a few plain words that take some lines"} {
			lines := s.Parted(said, room, px, canvas.Sans)
			if len(lines) < 2 || strings.ReplaceAll(strings.Join(lines, ""), " ", "") != strings.ReplaceAll(said, " ", "") {
				f.Errorf("%q is %q", said, lines)
			}
			for _, l := range lines {
				if s.WidthOf(l, px, canvas.Sans) > room {
					f.Errorf("%q is too long", l)
				}
			}
		}
	})
}

// Every figure is on one page of the sheets, those with long values too; a page outside them
// is the nearest.
func TestSheets(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		x, w := p.Shell().Across()
		columns := atlas.Columned(screens.Rect(x, atlas.PageTop, w, 0), 2)
		all := slices.Concat(groups(), groups(), groups())
		all[0].Rows = []words.Row{words.Plain("Fat", "45 %"), {Label: "Weight", Note: "large", Value: strings.Repeat("a value that goes on and on ", 9)}}
		for i := range all {
			for j := range all[i].Rows {
				if r := &all[i].Rows[j]; len(r.Note) > 20 {
					r.Note = "of those with a name"
				}
			}
		}
		draw := func(page int) (atlas.Place, atlas.Drawn) {
			s := p.Head(head)
			return s.Sheets(all, columns, p.Shell().End(), page), s.Finish(head)
		}
		first, _ := draw(-1)
		if first.Page != 0 || first.Pages < 2 {
			f.Fatalf("the first page is %v", first)
		}
		for page := range first.Pages {
			_, d := draw(page)
			f.Fits("a sheet", d)
		}
		if last, _ := draw(first.Pages + 3); last.Page != first.Pages-1 {
			f.Errorf("the last page is %v", last)
		}
	})
}

// A photograph is drawn where one is held and reads; its place has words where it does not
// and what stands for it where there is none.
func TestPhotographs(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		asked := map[string]bool{}
		read := func(key string, small bool) (image.Image, error) {
			if key == "torn" {
				return nil, errors.New("torn")
			}
			img := image.NewRGBA(image.Rect(0, 0, 40, 30))
			for i := range img.Pix {
				img.Pix[i] = 0xff
				if i%4 < 3 && !small {
					img.Pix[i] = 0
				}
			}
			asked[key] = small
			return img, nil
		}
		box := func(i int) image.Rectangle { return screens.Rect(100+400*i, 300, 300, 225) }
		middle := func(s *atlas.Sheet, r image.Rectangle) any {
			return s.Img.RGBAAt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
		}
		from := atlas.NewPhotographs(atlas.Pictures{Read: read, Log: &testkit.Log{}})
		stood := 0
		instead := func(image.Rectangle) { stood++ }
		s := p.Blank()
		s.Photographs(from, false, true, atlas.Shown{Key: "Brie", Held: true, Box: box(0), Otherwise: instead},
			atlas.Shown{Key: "torn", Held: true, Box: box(1), Otherwise: instead}, atlas.Shown{Box: box(2), Otherwise: instead})
		if middle(s, box(0)) != any(theme.Black) || stood != 1 || !inked(s.Img.SubImage(box(1)).(*image.RGBA)) {
			f.Errorf("the photograph is %v; %d others", middle(s, box(0)), stood)
		}
		s.Photographs(from, true, false, atlas.Shown{Key: "Feta", Held: true, Box: box(0)}, atlas.Shown{Box: box(1)})
		if small, ok := asked["Feta"]; !small || !ok {
			f.Error("the small one is not asked for")
		}
		if img, own := from.Whole("Brie", image.Pt(100, 100), 2); img.Bounds().Size() != image.Pt(80, 60) || own != image.Pt(40, 30) {
			f.Errorf("twice its size it is %v of %v", img.Bounds(), own)
		}
		if img, own := (*atlas.Photographs)(nil).Whole("Brie", image.Pt(100, 100), 2); img != nil || own != (image.Point{}) {
			f.Errorf("of none there is %v", own)
		}
		s.Photographs(nil, true, false, atlas.Shown{Key: "Feta", Held: true, Box: box(2)})
		if len(s.Cut) > 0 || !inked(s.Img.SubImage(box(2)).(*image.RGBA)) {
			f.Error("without photographs nothing is said")
		}

		s = p.Head(head)
		s.Credited(from, atlas.Shown{Key: "Brie", Held: true}, "Photograph: a person with a long name, Wikimedia Commons, CC BY-SA 4.0", screens.Rect(60, 200, 700, 560))
		f.Fits("a photograph with its credit", s.Finish(head))
	})
}

// A heading, a rule and a box are where they are put.
func TestHeadingsAndRules(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s, bar := p.Blank(), screens.Rect(100, 200, 500, atlas.HeadBar)
		s.Barred(bar, "Its cheeses")
		s.Ruled(100, 600, 300)
		s.Card(screens.Rect(100, 400, 300, 200))
		if s.Img.RGBAAt(bar.Max.X-2, bar.Min.Y+2) != theme.Black || s.Img.RGBAAt(350, 301) != theme.Line || s.Img.RGBAAt(250, 401) != theme.Black || s.Img.RGBAAt(250, 500) != theme.White {
			f.Error("a mark is not where it was put")
		}
	})
}

// A long title stands clear of the word for the page's kind of figure.
func TestALongTitleBesideItsKind(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const free = 10
		s := p.Head(words.Head{Title: "Propionibacterium freudenreichii of the Alps", Kind: "Sources"})
		frame := s.Finish(head).Frame
		size := frame.Bounds()
		from := atlas.KindLeft + s.WidthOf("Sources", atlas.KindPx, canvas.Sans) + free/2
		if size.Dx() < size.Dy() {
			from = size.Max.X - atlas.KindRight - s.WidthOf("Sources", atlas.SmallPx, canvas.Sans) - free - free/2
		}
		for y := range atlas.HeadRule {
			for x := from; x < from+free; x++ {
				if r, _, _, _ := frame.At(x, y).RGBA(); r != 0xffff {
					f.Fatalf("the title runs to the word at %d, %d", x, y)
				}
			}
		}
	})
}
