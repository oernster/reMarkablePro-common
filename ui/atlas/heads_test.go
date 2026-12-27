package atlas_test

import (
	"image"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

// inkedIn reports whether anything is drawn in a part of a frame.
func inkedIn(img *image.RGBA, r image.Rectangle) bool {
	return inked(img.SubImage(r).(*image.RGBA))
}

// A head names what the rows under it hold for: they stand in from it. It never stands at the
// foot of a column without one of them.
func TestAHeadOverItsRows(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const title, head, in = 74, 24 + 44, 30
		x, w := p.Shell().Across()
		columns := atlas.Columned(screens.Rect(x, atlas.PageTop, w, 0), 1)
		all := []words.Group{{Title: "Its figures", Rows: []words.Row{words.Plain("Fat", "45 %"), {Label: "The small wheel", Head: true}, words.Plain("Weight", "2 kg")}}}
		under := atlas.PageTop + title + atlas.FiguresStep // what stands under the first row
		draw := func(foot, page int) (int, atlas.Drawn) {
			s := p.Head(headOf)
			pages := s.Grouped(all, columns, foot, atlas.FiguresStep, page)
			return pages, s.Finish(headOf)
		}
		pages, d := draw(under+head+atlas.FiguresStep, 0)
		if pages != 1 {
			f.Errorf("%d pages where there is room for all", pages)
		}
		rule := under + head + atlas.FiguresStep
		if inkedIn(d.Frame, image.Rect(x, under+head, x+in, rule)) || !inkedIn(d.Frame, image.Rect(x, under, x+in, under+head)) {
			f.Error("the row does not stand in from its head")
		}
		if pages, d = draw(under+head, 0); pages != 2 || inkedIn(d.Frame, image.Rect(x, under, x+w, under+head)) {
			f.Errorf("a head stands alone at the foot of one of %d pages", pages)
		}
		all[0].Rows[1] = words.Row{Note: strings.Repeat("in the words of its document ", 12), Head: true}
		_, d = draw(p.Shell().End(), 0)
		f.Fits("a head of a note", d)
	})
}

var headOf = words.Head{Title: "Cheeses", Kind: "Sources", Credit: "Nobody."}

// A credit with no room on one line stands on two over the foot; one with no room on those is
// among the words that are cut.
func TestALongCredit(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		h := headOf
		const one = "Words: a person with a long name, somewhere, CC BY-SA 4.0. "
		for times, cut := range map[int]bool{1: false, 3: false, 9: true} {
			h.Credit = strings.Repeat(one, times)
			s := p.Head(h)
			if d := s.Finish(h); (len(d.Cut) > 0) != cut {
				f.Errorf("a credit of %d sentences cuts %q", times, d.Cut)
			}
		}
	})
}
