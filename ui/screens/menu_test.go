package screens

import (
	"bytes"
	"context"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Every row is drawn, large enough for a finger, in the lower right corner; the rest of the
// page stays as it was.
func TestTheMenuIsAPanelOverTheCornerOfThePage(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const finger, inside = 100, 20
	labels := []string{BackLabel, "About these figures", AboutLabel, LicenceLabel, CloseLabel("The Inkquirer")}
	for l, g := range layouts(len(labels)) {
		page := canvas.NewWhite(fonts, g.Width, g.Height)
		page.Fill(page.Img.Rect, theme.Yellow)
		img := NewPainter(g, fonts).Menu(page.Img, labels)
		panel := g.Menu[0].Union(g.Menu[len(g.Menu)-1])
		if panel.Max.X <= g.Width*3/4 || panel.Max.Y <= g.Height*3/4 || panel.Min.X <= g.Width/2 {
			t.Errorf("%s: the panel is at %v", l, panel)
		}
		for i, r := range g.Menu {
			if r.Dy() < finger || !inked(img, r.Inset(inside)) {
				t.Errorf("%s: row %d at %v is small or empty", l, i, r)
			}
			if w := page.StyledWidth(labels[i], MenuPx, canvas.SansBold); w > MenuRoom {
				t.Errorf("%s: %q is %d wide in %d", l, labels[i], w, MenuRoom)
			}
		}
		around := panel.Inset(-menuEdge)
		for y := range g.Height {
			for x := range g.Width {
				if !image.Pt(x, y).In(around) && img.At(x, y) != img.At(0, 0) {
					t.Fatalf("%s: the page is drawn on at %d, %d", l, x, y)
				}
			}
		}
	}
}

// The menu opens over a copy of the page showing. A page of another size, as after a turn, is
// drawn again without being shown.
func TestTheMenuOpensOverThePageShowing(t *testing.T) {
	t.Parallel()
	ses, s, _ := rig(1)
	g := For(surface.Landscape, 2)
	paged := func(w, h int, says string) *image.RGBA {
		return &image.RGBA{Pix: []byte(says), Rect: image.Rect(0, 0, w, h)}
	}
	var of Showing
	drawn := 0
	over := of.Over(func() {
		drawn++
		of.Show(ses, paged(g.Width, g.Height, "turned"))
	})(ses)

	first := paged(g.Width, g.Height, "page")
	of.Show(ses, first)
	expect(t, s, "page")
	under := over.Under()
	under.Pix[0] = 'x'
	if !bytes.Equal(first.Pix, []byte("page")) || drawn != 0 {
		t.Errorf("the page became %q after %d drawings", first.Pix, drawn)
	}

	of.Show(ses, paged(g.Height, g.Width, "upright"))
	expect(t, s, "upright")
	if got := string(over.Under().Pix); got != "turned" || drawn != 1 {
		t.Errorf("once turned it opens over %q after %d drawings", got, drawn)
	}
	if len(s.shown) != 0 {
		t.Errorf("the page under the menu was shown: %q", <-s.shown)
	}
	of.Show(ses, first)
	expect(t, s, "page")
}

// The menu's buttons answer over the page as they are drawn.
func TestTheMenuIsShownOverItsPage(t *testing.T) {
	t.Parallel()
	ses, s, _ := rig(1)
	ses.Under = func() *image.RGBA { return drawn(" over a page") }
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan int)
	go func() { got <- ses.Menu(ctx) }()
	expect(t, s, "menu over a page")
	cancel()
	if i := <-got; i != Gone {
		t.Errorf("cancelled: answered %d, want Gone", i)
	}
}
