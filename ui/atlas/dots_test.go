package atlas_test

import (
	"image"
	"testing"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// Years far apart have a dot each; those close together have one along them all; the key shows both
// kinds.
func TestTheYearsOfALineAreDotted(t *testing.T) {
	const y, keyY, one, several = 600, 900, 300, 500
	pace := dates.Pace{{From: 1000, To: 2000, Step: 100, Share: 100}}
	line := atlas.Dated{StepY: 460, Box: image.Rect(300, 500, 1300, 700)}
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		s := p.Head(head)
		s.Dotted(line, pace, []int{1500, 1100, 1510, 1520}, y)
		s.DotKey(image.Pt(one, keyY), image.Pt(several, keyY))
		d := s.Finish(head)
		f.Fits("the dots", d)
		for what, at := range map[string]struct {
			x, y   int
			yellow bool
		}{
			"a year alone":        {400, y, true},
			"the first of three":  {795, y, true},
			"the last of three":   {825, y, true},
			"a year not asked of": {600, y, false},
			"the key's one":       {one, keyY, true},
			"beside its several":  {several - 15, keyY, true},
		} {
			if got := d.Frame.RGBAAt(at.x, at.y) == theme.Yellow; got != at.yellow {
				f.Errorf("%s: yellow %v", what, got)
			}
		}
	})
}
