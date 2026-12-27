package atlas_test

import (
	"image"
	"slices"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Choices stand under their heading, each answering with what it is; one that is chosen is
// white on black; what stands under them starts below the last.
func TestOptions(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const across, rows = 2, 2
		at := atlas.OptionsFrom(atlas.Margin, atlas.PageTop, 1000, across, rows)
		if len(at.Of) != across*rows || at.Of[0].Min.Y <= at.Bar.Max.Y || at.Next() <= at.Of[rows*across-1].Max.Y || at.Of[0].Dy() != atlas.OptionTall {
			f.Errorf("they stand at %v", at)
		}
		s := p.Head(head)
		s.Options("Family", at, []words.Option{{Name: "Pendulum", Count: 32, At: 5}, {Name: "Spring", Count: 1069, On: true, At: 6}, {Name: "All of them", Count: words.NoCount, At: 9}}, openThing)
		d := s.Finish(head)
		f.Fits("choices", d)
		if !slices.Equal(acts(d, openThing), []int{5, 6, 9}) {
			f.Errorf("they answer %v", acts(d, openThing))
		}
		for i, want := range []any{theme.White, theme.Black, theme.White} {
			if got := d.Frame.RGBAAt(at.Of[i].Min.X+8, at.Of[i].Min.Y+8); got != want {
				f.Errorf("choice %d is on %v", i, got)
			}
		}
		s = p.Blank()
		s.Option(at.Of[0], words.Option{Name: strings.Repeat("Longcase ", 9)}, openThing)
		if len(s.Cut) != 1 {
			f.Errorf("a name too long is told as %q", s.Cut)
		}
		s = p.Blank()
		s.Option(at.Of[0], words.Option{Name: "National Museum of American History", Count: 29}, openThing)
		upper := at.Of[0].Inset(8)
		upper.Max.Y = upper.Min.Y + upper.Dy()/3
		if len(s.Cut) != 0 || !inkedIn(s.Img, upper) {
			f.Errorf("a long name does not stand on two lines, told as %q", s.Cut)
		}
		s = p.Blank()
		s.Option(image.Rect(100, 300, 289, 380), words.Option{Name: "Not known", Count: 21}, openThing)
		if len(s.Cut) != 0 {
			f.Errorf("a name that nearly fits is not set closer, told as %q", s.Cut)
		}
		for tall, cut := range map[int]int{atlas.OptionTall: 1, 108: 0} { // the taller has room for three lines
			s = p.Blank()
			s.Option(image.Rect(100, 300, 580, 300+tall), words.Option{Name: "National Museum of African American History and Culture", Count: 9}, openThing)
			if len(s.Cut) != cut {
				f.Errorf("a name of three lines in %d is told as %q", tall, s.Cut)
			}
		}
	})
}

// The table takes the largest size that its place holds; one with no room for it says so. A
// row whose things differ has the sign.
func TestThingsSideBySide(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const names, wide = 300, 1500
		table := func(tall int) atlas.Table {
			r := image.Rect(atlas.Margin, atlas.PageTop, atlas.Margin+wide, atlas.PageTop+tall)
			side := r
			side.Max.X = r.Min.X + names
			return atlas.Table{Names: side, Rows: r, Columns: atlas.Grid(image.Rect(side.Max.X, r.Min.Y, r.Max.X, r.Max.Y), 2, 1, 0)}
		}
		row := words.Compared{Name: "Materials", Cells: []string{strings.Repeat("brass and steel ", 8), "oak"}}
		for _, c := range []struct {
			tall int
			cut  bool
		}{{600, false}, {260, false}, {90, true}} {
			s := p.Head(head)
			s.Compared([]words.Compared{row}, table(c.tall))
			if d := s.Finish(head); len(d.Cut) > 0 != c.cut {
				f.Errorf("%d tall cuts %q", c.tall, d.Cut)
			}
		}
		at := table(600)
		sign := image.Rect(at.Names.Max.X-44, at.Rows.Min.Y+8, at.Names.Max.X, at.Rows.Min.Y+70)
		for _, differs := range []bool{false, true} {
			s := p.Blank()
			row.Differs = differs
			s.Compared([]words.Compared{row}, at)
			if inkedIn(s.Img, sign) != differs {
				f.Errorf("a row that differs, %v, has the sign: %v", differs, !differs)
			}
		}
	})
}

// The place of no photograph says so, in brief where it is narrow.
func TestWithoutAPhotograph(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		s.Without("no object of this kind here", "none", image.Rect(100, 200, 500, 500))
		s.Without("no object of this kind here", "none", image.Rect(600, 200, 700, 300))
		f.Fits("the empty places", s.Finish(head))
	})
}

// Both arrows of a figure answer while they have somewhere to go; the limit stands under it.
func TestStepper(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		less, more := atlas.Asks{Act: openThing, At: 1}, atlas.Asks{Act: openThing, At: 2}
		for _, c := range []struct {
			of   words.Stepper
			want []int
		}{
			{words.Stepper{Label: "Length", Value: "1.000 m", Less: true, More: true}, []int{1, 2}},
			{words.Stepper{Label: "Length", Value: "0.050 m", Under: "the least is 0.050 m", More: true}, []int{2}},
			{words.Stepper{Label: "Length", Value: "100.0 m", Under: "the most is 100.0 m", Less: true}, []int{1}},
		} {
			s := p.Head(head)
			s.Stepper(image.Rect(100, 300, 700, 420), c.of, less, more)
			d := s.Finish(head)
			f.Fits(c.of.Value, d)
			if !slices.Equal(acts(d, openThing), c.want) {
				f.Errorf("%v answers %v", c.of, acts(d, openThing))
			}
		}
	})
}

// Paragraphs stand beside a picture until its foot, then under it over the whole width; they
// are made smaller to end over their foot and say when they cannot.
func TestFlowed(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		flow := atlas.Flow{Beside: atlas.Column{X: 800, Room: 600, TitleY: 260}, Under: atlas.Column{X: atlas.Margin, Room: 1300}, Turn: 500, Foot: 900}
		said := []atlas.Said{{Words: strings.Repeat("The wheel turns by one tooth. ", 20)}, {Words: "From the book of a maker.", Aside: true}}
		s := p.Head(head)
		end := s.Flowed(said, flow, atlas.ReadPx, atlas.AxisPx)
		if end > flow.Foot || end <= flow.Turn {
			f.Errorf("they end at %d", end)
		}
		f.Fits("a flow", s.Finish(head))
		if !inkedIn(s.Img, image.Rect(atlas.Margin, flow.Turn+20, 700, end)) {
			f.Errorf("nothing stands under the picture")
		}
		if large, small := s.FlowEnd(said, flow, atlas.ReadPx), s.FlowEnd(said, flow, atlas.AxisPx); large <= small || len(s.Cut) > 0 {
			f.Errorf("larger words end at %d, smaller ones at %d", large, small)
		}
		narrow := flow
		narrow.Under, narrow.Foot = atlas.Column{}, 400
		s.Flowed(said, narrow, atlas.ReadPx, atlas.AxisPx)
		if len(s.Cut) != 1 {
			f.Errorf("a flow with no room is told as %q", s.Cut)
		}
		s = p.Blank()
		s.Flowed([]atlas.Said{{Words: strings.Repeat("w", 90)}}, flow, atlas.AxisPx, atlas.AxisPx)
		if len(s.Cut) == 0 {
			f.Errorf("a word wider than its line is not told")
		}
	})
}

// Letters no font has are one sign, however many stand together.
func TestLegible(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	if got := atlas.Legible("the 水運 tower", atlas.Has(fonts)); got != "the … tower" {
		t.Errorf("%q", got)
	}
}

// A place that leads on answers as a whole, has a long name in two lines and tells when it is cut.
func TestLinked(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		s.Linked(image.Rect(100, 300, 700, 390), "Anchor escapement", openThing, 4)
		d := s.Finish(head)
		f.Fits("a link", d)
		if !slices.Equal(acts(d, openThing), []int{4}) {
			f.Errorf("it answers %v", acts(d, openThing))
		}
		s = p.Blank()
		s.Linked(image.Rect(100, 300, 400, 390), "Anchor escapement", openThing, 4)
		if len(s.Cut) > 0 {
			f.Errorf("a name on two lines is told as %q", s.Cut)
		}
		s = p.Blank()
		s.Linked(image.Rect(100, 300, 200, 390), "Anchor escapement", openThing, 4)
		if len(s.Cut) == 0 {
			f.Errorf("a name too long is told as %q", s.Cut)
		}
	})
}
