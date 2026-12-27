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
