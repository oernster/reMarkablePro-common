package screens

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

func sampleFoot(g Geometry, drawn *[]int) Foot {
	const margin, top, bars = 40, 1500, 64
	return Foot{
		Labels: []string{"One", "Another", "Third"}, Left: margin, Top: top,
		Menu: Rect(g.Width-margin-bars, top, bars, FootHeight),
		Sign: func(c canvas.Canvas, control int, marked bool) {
			if marked {
				*drawn = append(*drawn, control)
			}
			Strokes(c, theme.Black, 5, [][2]float64{{-10, 0}, {10, 0}})
		},
	}
}

// The controls stand in order between the margin and the menu's button, none
// touching another, whichever is marked.
func TestTheFootsControls(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l, 1)
		p := NewPainter(g, fonts)
		var drawn []int
		f := sampleFoot(g, &drawn)
		for marked := NoControl; marked < len(f.Labels); marked++ {
			x := f.Left
			for i, r := range p.FootCells(f, marked) {
				if r.Min.X < x || r.Max.X >= f.Menu.Min.X || r.Dy() != FootHeight {
					t.Errorf("%s, %d marked: control %d is at %v", l, marked, i, r)
				}
				x = r.Max.X
			}
		}
		c := p.frame()
		p.Foot(c, f, 1)
		if len(drawn) != 1 || drawn[0] != 1 {
			t.Errorf("marked signs %v", drawn)
		}
		for i, r := range append(p.FootCells(f, 1), f.Menu) {
			if !inked(c.Img, r) {
				t.Errorf("%s: nothing drawn for control %d", l, i)
			}
		}
	}
}

func inked(img *image.RGBA, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) != theme.White {
				return true
			}
		}
	}
	return false
}

// A page's buttons stand on one row without touching, with room between them
// for the page count at its widest and the squares asked for.
func TestAPagedScreen(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const margin, barTop = 40, 1400
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		for beside := range 2 {
			g := For(l, 1).Paged(margin, barTop, beside)
			row := []image.Rectangle{g.StoryBack}
			for i := range beside {
				row = append(row, g.BesideBack(i))
			}
			row = append(row, g.StoryPageCount, g.StoryPrev, g.StoryNext)
			for i, r := range row {
				if r.Min.Y != barTop || r.Max.X > g.Width-margin || i > 0 && r.Min.X < row[i-1].Max.X {
					t.Errorf("%s, %d beside: part %d of the row is at %v", l, beside, i, r)
				}
			}
			c := canvas.New(fonts, 1, 1)
			if w := c.TextWidth(PageCountSample, StoryPx, false); w > g.StoryPageCount.Dx() {
				t.Errorf("%s, %d beside: the page count needs %d of %d", l, beside, w, g.StoryPageCount.Dx())
			}
			if g.StoryBody.Max.Y > barTop {
				t.Errorf("the body ends at %d", g.StoryBody.Max.Y)
			}
		}
	}
}

func TestPages(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ n, per, page, pages, from, to int }{{0, 7, 0, 1, 0, 0}, {7, 7, 0, 1, 0, 7}, {8, 7, 1, 2, 7, 8}} {
		if got := Pages(c.n, c.per); got != c.pages {
			t.Errorf("%d at %d a page take %d", c.n, c.per, got)
		}
		if from, to := OnPage(c.n, c.per, c.page); from != c.from || to != c.to {
			t.Errorf("page %d of %d holds %d to %d", c.page, c.n, from, to)
		}
	}
}
