package atlas_test

import (
	"image"
	"slices"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
)

// The page of a copy holds its words with nothing missing and with something, the button back too.
func TestThePageOfACopy(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		of := words.Copied{Title: "Your things are copied", Where: "All 9 things are in one file on this tablet:", Path: "/home/root/inkthings-collection.html",
			Says: words.CopySays("InkThings", "every figure, your handwriting as you wrote it and the pages of notes", "Your things themselves stay as they are.")}
		for _, short := range []string{"", "The notes of 88 things could not be read. They are not in it."} {
			of.Short = short
			s := p.Head(head)
			s.Copied(of, atlas.Button{Label: "Back to my things", Act: atlas.Go, At: atlas.NavFirst})
			f.Fits("a copy", s.Finish(head))
		}
	})
}

// The arrows in a heading's bar go to the pages on either side, round the ends; a list of one page
// leaves the bar whole.
func TestTurningInABar(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		bar := image.Rect(100, 200, 900, 200+atlas.HeadBar)
		for _, c := range []struct{ page, pages, earlier, later int }{{0, 3, 2, 1}, {2, 3, 1, 0}, {98, 99, 97, 0}} {
			s := p.Head(head)
			left := s.Turned(bar, atlas.Place{Page: c.page, Pages: c.pages}, atlas.Turn)
			s.Barred(left, "Things")
			d := s.Finish(head)
			f.Fits("a bar", d)
			var to []int
			for _, spot := range d.Spots {
				if spot.Act == atlas.Turn {
					to = append(to, spot.At)
				}
			}
			if !slices.Equal(to, []int{c.earlier, c.later}) || !left.In(bar) || left == bar {
				f.Errorf("page %d of %d leads to %v and leaves %v", c.page, c.pages, to, left)
			}
		}
		if s := p.Head(head); s.Turned(bar, atlas.Place{Pages: 1}, atlas.Turn) != bar {
			f.Errorf("one page takes some of the bar")
		}
	})
}
