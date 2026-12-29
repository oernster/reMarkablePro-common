package atlaskit

import (
	"fmt"
	"image"
	"slices"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Coming are the words an article's page may add.
var Coming = []string{"", reader.SaysFetching, reader.SaysOffline, reader.SaysRefused, reader.SaysNone}

// Fit holds pages drawn in one layout to their words and their places.
type Fit struct {
	*testing.T
	Fonts *canvas.Fonts
	has   func(rune) bool
}

// Over runs a test in each layout with fonts of its own, the work of each cut into
// parts done at once.
func Over(t *testing.T, parts int, test func(f Fit, l surface.Layout, part int)) {
	t.Parallel()
	for i := range 2 * parts {
		l := []surface.Layout{surface.Landscape, surface.Portrait}[i%2]
		t.Run(fmt.Sprint(l, i/2), func(t *testing.T) {
			t.Parallel()
			fonts, err := canvas.NewFonts()
			if err != nil {
				t.Fatal(err)
			}
			test(Fit{t, fonts, atlas.Has(fonts)}, l, i/2)
		})
	}
}

// Letters holds words to the letters the font has.
func (f Fit) Letters(what, words string) {
	f.Helper()
	for _, l := range words {
		if !f.has(l) {
			f.Errorf("%s: the font has no %q", what, l)
		}
	}
}

// Fits holds a page to saying all of its words with every place to tap on it
// and none over another.
func (f Fit) Fits(what string, d atlas.Drawn) {
	f.Helper()
	f.Worded(what, d)
	for i, s := range d.Spots {
		for _, o := range d.Spots[:i] {
			if s.Box.Overlaps(o.Box) {
				f.Errorf("%s: %d at %v and %d at %v overlap", what, s.Act, s.Box, o.Act, o.Box)
			}
		}
	}
}

// Worded holds a page to saying all of its words with every place to tap on it. The
// frame is then drawn on again.
func (f Fit) Worded(what string, d atlas.Drawn) {
	f.Helper()
	for _, words := range d.Cut {
		f.Errorf("%s cuts %q", what, words)
	}
	for _, s := range d.Spots {
		if s.Box.Empty() || !s.Box.In(d.Frame.Bounds()) {
			f.Errorf("%s: %v of %d leaves the frame", what, s.Box, s.Act)
		}
	}
	f.Fonts.Again(d.Frame)
}

// EachPage holds each page of a list to its place, for as long as one leads to the
// next.
func (f Fit) EachPage(what string, draw func(page int) atlas.Drawn) {
	f.Helper()
	for page := 0; ; page++ {
		d := draw(page)
		f.Fits(fmt.Sprintf("%s, page %d", what, page+1), d)
		if !slices.ContainsFunc(d.Spots, func(s atlas.Spot) bool { return s.Act == atlas.Turn && s.At > page }) {
			return
		}
	}
}

// EveryFigure holds every page of a thing's figures to its place and the font.
func (f Fit) EveryFigure(p *atlas.Painter, h words.Head, of words.Figures) {
	f.Helper()
	for _, g := range of.Groups {
		for _, row := range g.Rows {
			f.Letters(of.Name, row.Label+row.Note+row.Value+row.Short)
		}
	}
	f.EachPage("every figure of "+of.Name, func(page int) atlas.Drawn { return p.Figures(h, of, page, Coming[page%len(Coming)]) })
}

// About holds what About says to naming what the atlas ships from others and to ending above Back
// with a blank strip between them.
func (f Fit) About(p *atlas.Painter, a screens.About) {
	f.Helper()
	f.AboutDrawn(p.About(a), p.Shell().AboutBack, a)
}

// AboutDrawn is About for an app whose painter is its own: img is About as drawn and back is where its
// Back stands.
func (f Fit) AboutDrawn(img *image.RGBA, back image.Rectangle, a screens.About) {
	f.Helper()
	// strip is shorter than a line is tall, so no line can pass it unseen.
	const strip = 25
	if len(a.Credits) == 0 {
		f.Fatal("About names no source of what is built in")
	}
	above := image.Rect(0, back.Min.Y-strip, img.Bounds().Dx(), back.Min.Y)
	for y := above.Min.Y; y < above.Max.Y; y++ {
		for x := above.Min.X; x < above.Max.X; x++ {
			if img.RGBAAt(x, y) != theme.White {
				f.Fatalf("words reach Back at %v", back)
			}
		}
	}
}
