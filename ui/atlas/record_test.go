package atlas_test

import (
	"image"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// A record is measured as it is drawn; a value too long for one line has more and pushes the rows
// after it down, each with a rule under it.
func TestARecord(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const names = 300
		as := atlas.Set{Px: 42, Step: 52, Air: 22}
		at := atlas.Column{X: atlas.Margin, Room: 1000, TitleY: 300}
		short := []words.Row{words.Plain("Date", "1951"), words.Plain("Maker", "not known")}
		long := []words.Row{words.Plain("Date", strings.Repeat("about 1951 ", 9)), short[1]}
		s := p.Blank()
		end := s.Record(short, at, names, as)
		if want := at.TitleY + len(short)*(as.Step+as.Air); end != want || s.RecordEnd(short, at, names, as) != want {
			f.Errorf("two rows end at %d, not %d", end, want)
		}
		if s.Img.RGBAAt(at.X+at.Room/2, at.TitleY+18) == theme.White {
			f.Error("no rule stands under the first row")
		}
		if more := s.RecordEnd(long, at, names, as); more <= end || (more-end)%as.Step != 0 {
			f.Errorf("a long value ends the record at %d after %d", more, end)
		}
		blank := p.Blank()
		blank.RecordEnd(long, at, names, as)
		if inkedIn(blank.Img, blank.Img.Bounds()) {
			f.Error("a record measured is drawn")
		}
	})
}

// Whole sentences are told: those that must be in the largest letters with room for them, then as
// many more as have room. One that has none is told of.
func TestWholeSentencesAreTold(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const from, to = 42, 34
		said := []string{strings.Repeat("first ", 30), strings.Repeat("second ", 30), strings.Repeat("third ", 30)}
		flow := func(foot int) atlas.Flow {
			return atlas.Flow{Beside: atlas.Column{X: atlas.Margin, Room: 1000, TitleY: 200}, Foot: foot}
		}
		all := func(n int) []atlas.Said { return []atlas.Said{{Words: strings.Join(said[:n], " ")}} }
		s := p.Blank()
		if end := s.Told(nil, 1, flow(300), from, to); end != 200 {
			f.Errorf("nothing told ends at %d", end)
		}
		for n := 1; n <= len(said); n++ {
			foot := s.FlowEnd(all(n), flow(0), from)
			if end := s.Told(said, 1, flow(foot), from, to); end != foot {
				f.Errorf("%d sentences end at %d, not %d", n, end, foot)
			}
		}
		tight := s.FlowEnd(all(2), flow(0), to)
		if end := s.Told(said, 2, flow(tight), from, to); end != tight || len(s.Cut) != 0 {
			f.Errorf("two that must be told end at %d, not %d; cut %q", end, tight, s.Cut)
		}
		if s.Told(said, 3, flow(tight), from, to); len(s.Cut) != 1 {
			f.Errorf("three with no room are told as %q", s.Cut)
		}
	})
}

// A word that must be seen stands white on black as wide as it says.
func TestATag(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const px = 40
		s, at := p.Blank(), image.Pt(100, 300)
		end := s.Tag("Model", at, px)
		if end <= at.X+s.WidthOf("Model", px, canvas.SansBold) || s.Img.RGBAAt(at.X+2, at.Y) != theme.Black || s.Img.RGBAAt(end+1, at.Y) != theme.White {
			f.Errorf("it ends at %d", end)
		}
	})
}
