package atlas_test

import (
	"image"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// A name with no room on one line in bold stands on two where the page asks for it.
func TestALongNameStandsOnTwoLines(t *testing.T) {
	const high, down, first, see, long = 78, 4, 270, openThing, "Something with a long name for one line"
	of := words.Times{
		Pace: dates.Pace{{From: 1000, To: 2000, Step: 100, Share: 100}}, Lines: []words.TimeLine{{Name: "Europe"}},
		Rows: []words.Happened{{Year: 1500, Date: "1500", Sort: "sale", Label: long, Place: "London, England"}},
	}
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		at := p.Shell().Times(1, high, down, first)
		at.Cells[0].Max = at.Cells[0].Min.Add(image.Pt(860, 120))
		one, two := p.Head(head), p.Head(head)
		one.Times(at, of, 0, see, see)
		at.Two = true
		two.Times(at, of, 0, see, see)
		f.Fits("a name on two lines", two.Finish(head))
		cell := at.Cells[0]
		ink := func(d atlas.Drawn) (n int) { // in the band over the first of two lines alone
			for y := cell.Min.Y; y < cell.Min.Y+cell.Dy()/6; y++ {
				for x := cell.Min.X + first; x < cell.Max.X; x++ {
					if d.Frame.RGBAAt(x, y) == theme.Black {
						n++
					}
				}
			}
			return n
		}
		if a, b := ink(one.Finish(head)), ink(two.Finish(head)); b <= a {
			f.Errorf("the name starts no higher: %d and %d", a, b)
		}
	})
}

// Every line of time and everything listed answers with its own place; the disc of what is listed
// stands on the line at its year; the page is the one that has what was last looked at.
func TestTheTimesOfAPage(t *testing.T) {
	const chooseLine, see, high, down, first = openThing, openThing + 1, 78, 4, 270
	of := words.Times{
		Pace:  dates.Pace{{From: -1000, To: 1000, Step: 500, Share: 40}, {From: 1000, To: 2000, Step: 100, Share: 60}},
		Lines: []words.TimeLine{{Name: "Europe"}, {Name: "Middle East and Central Asia", On: true}},
	}
	const rows = 20
	for i := range rows {
		of.Rows = append(of.Rows, words.Happened{At: rows - i, Line: 1, Year: 1000 + i*50, Date: "about 1000", Sort: "struck down by a court", Label: "Something with a long name that asks for more room", Place: "Philadelphia, United States"})
		of.Lines[1].Years = append(of.Lines[1].Years, 1000+i*50)
	}
	of.Chosen = rows - 1
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		at := p.Shell().Times(len(of.Lines), high, down, first)
		place := s.Times(at, of, -1, chooseLine, see)
		s.Turning(place)
		d := s.Finish(head)
		f.Fits("the times", d)
		if place.To != rows || place.Onward != "Later" {
			f.Errorf("the page is %+v", place)
		}
		lines, listed := 0, 0
		for _, spot := range d.Spots {
			switch spot.Act {
			case chooseLine:
				if spot.At != lines || spot.Box != at.Rows[lines] {
					f.Errorf("line %d answers as %d in %v", lines, spot.At, spot.Box)
				}
				lines++
			case see:
				if want := of.Rows[place.From+listed].At; spot.At != want {
					f.Errorf("cell %d answers as %d, not %d", listed, spot.At, want)
				}
				listed++
			}
		}
		if lines != len(of.Lines) || listed != place.To-place.From {
			f.Errorf("%d lines and %d of the list answer", lines, listed)
		}
		row, line := at.Rows[1], at.Line.Box
		on := image.Pt(line.Min.X+int(of.Pace.At(of.Rows[rows-1].Year)*float64(line.Dx())), row.Min.Y+row.Dy()/2)
		if got := d.Frame.RGBAAt(on.X, on.Y); got != theme.Yellow {
			f.Errorf("the disc is %v at %v", got, on)
		}
	})
}

// Those too near one another for a dot each have one between them with their number; a page whose
// numbers stand for something else has it plain. One on two lines has a dot on each.
func TestDotsThatWouldLieOnOneAnother(t *testing.T) {
	const high, down, first, see = 78, 4, 270, openThing
	of := words.Times{
		Pace:  dates.Pace{{From: 1000, To: 2000, Step: 100, Share: 100}},
		Lines: []words.TimeLine{{Name: "Europe"}, {Name: "Asia"}},
	}
	for i, year := range []int{1200, 1201, 1700} {
		of.Rows = append(of.Rows, words.Happened{At: i, Year: year, Date: "then", Sort: "made", Label: "Something", Place: "London"})
	}
	of.Rows[2].Others = []int{1}
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		at := p.Shell().Times(len(of.Lines), high, down, first)
		draw := func(plain bool) atlas.Drawn {
			s := p.Head(head)
			at.Plain = plain
			s.Times(at, of, 0, see, see)
			return s.Finish(head)
		}
		numbered, plain := draw(false), draw(true)
		f.Fits("the dots", numbered)
		black := func(d atlas.Drawn, line, year int) (n int) { // inside the edge of a dot
			const reach = 7
			r, box := at.Rows[line], at.Line.Box
			x, y := box.Min.X+int(of.Pace.At(year)*float64(box.Dx())), r.Min.Y+r.Dy()/2
			for dy := -reach; dy <= reach; dy++ {
				for dx := -reach; dx <= reach; dx++ {
					if d.Frame.RGBAAt(x+dx, y+dy) == theme.Black {
						n++
					}
				}
			}
			return n
		}
		if black(numbered, 0, 1200) == 0 || black(plain, 0, 1200) != 0 {
			f.Errorf("the dot of two has %d black in it, a plain one %d", black(numbered, 0, 1200), black(plain, 0, 1200))
		}
		for line := range of.Lines {
			if black(numbered, line, 1700) != 0 {
				f.Errorf("no dot of one on line %d", line)
			}
		}
	})
}

// The first on a page is told by its place among all, whichever way the page is asked for.
func TestTheFirstOfAPage(t *testing.T) {
	t.Parallel()
	at := atlas.Times{Cells: make([]image.Rectangle, 2)}
	of := words.Times{Rows: []words.Happened{{At: 3}, {At: 5}, {At: 8}, {At: 9}}, Chosen: 3}
	for page, want := range map[int]int{0: 3, 1: 8, -1: 8} {
		if got := at.FirstOn(of, page); got != want {
			t.Errorf("page %d starts at %d, not %d", page, got, want)
		}
	}
}

// A date with no room beside what happened stands under it, before the sort and the place.
func TestALongDateInAList(t *testing.T) {
	const see, first = openThing, 270
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		cell := image.Rect(60, 300, 1080, 402)
		long := words.Happened{Date: "the early part of the third century BC", Sort: "dissected", Label: "Two of them open human bodies in one city", Place: "Alexandria, Egypt"}
		s.Happened(cell, long, first, see)
		long.Date, long.Label = "between the 4th century BC and the 2nd century AD", "On the body and its parts"
		s.Happened(cell.Add(image.Pt(0, cell.Dy())), long, first, see)
		d := s.Finish(head)
		f.Fits("a long date", d)
		if low := image.Rect(cell.Min.X+first, cell.Max.Y+60, cell.Min.X+first+first, cell.Max.Y+cell.Dy()); !inked(d.Frame.SubImage(low).(*image.RGBA)) {
			f.Error("the date is not under what happened")
		}
	})
}
