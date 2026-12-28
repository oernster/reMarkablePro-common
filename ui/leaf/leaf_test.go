package leaf_test

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/larder"
	"remarkablepro-common/testkit/leafkit/sample"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"
)

const motto = "What the tests are drawn from"

var about = screens.About{Title: "Sample"}

func painter(t *testing.T, l surface.Layout) *leaf.Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return leaf.New(l, fonts, about, motto, leafkit.Grey)
}

// Every page of the sample holds its words in both layouts and leads somewhere.
func TestEveryPageOfTheSample(t *testing.T) {
	leafkit.Crawl{Book: sample.Book{}, Name: about.Title, Motto: motto, Kinds: []string{"Schematic"}, Least: sample.Listed + 10}.Everywhere(t)
}

// Each kind of block, chart and drawing looks as it did when it was reviewed.
func TestThePagesLookAsReviewed(t *testing.T) {
	t.Parallel()
	pages := map[string]leaves.Link{
		"front": {}, "list": leaves.At(sample.Things, "", ""), "thing": leaves.At(sample.Things, sample.Thing, "7"), "told": leaves.At(sample.Things, sample.Told, ""), "shown": leaves.At(sample.Things, sample.Shown, ""),
		"charts": leaves.At(sample.Charts, "", ""), "timeline": leaves.At(sample.Charts, sample.Timeline, ""), "world": leaves.At(sample.Charts, sample.World, ""), "laboratory": leaves.At(sample.Laboratory, "", ""),
	}
	for name, at := range pages {
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			t.Run(name+"-"+string(l), func(t *testing.T) {
				t.Parallel()
				d := leafkit.Desk(sample.Book{}, &testkit.Kept[dials.Set]{})
				d.Do(leaves.To(at))
				testkit.Golden(t, name+"-"+string(l), leaf.Shown(d, painter(t, l), "").Frame)
			})
		}
	}
}

// So do the pages that every almanac has.
func TestThePagesOfAnAlmanac(t *testing.T) {
	t.Parallel()
	lab := func(view string) leaves.Link { return leaves.At(larder.Laboratory, view, "") }
	for name, at := range map[string]leaves.Link{
		"history": leaves.At(larder.History, "", ""), "moment": leaves.At(larder.History, compendium.MomentView, "m1"), "people": leaves.At(larder.History, compendium.PeopleView, ""), "patent": leaves.At(larder.History, compendium.PatentView, "US 1"),
		"recipe": leaves.At(larder.Workshop, larder.RecipeView, "cups"), "recipe-warned": leaves.At(larder.Workshop, larder.RecipeView, "hot"), "scaler": lab(compendium.ScalerView), "times": lab(compendium.TimesView), "mix": lab(compendium.MixView), "temperature": lab(compendium.WarmthView), "sweet": leaves.At(larder.Sweets, larder.SweetView, "fudge"),
	} {
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			t.Run(name+"-"+string(l), func(t *testing.T) {
				t.Parallel()
				d := leafkit.Desk(larder.New(), &testkit.Kept[dials.Set]{})
				d.Do(leaves.To(at))
				testkit.Golden(t, name+"-"+string(l), leaf.Shown(d, painter(t, l), "").Frame)
			})
		}
	}
}

// overfull is a page with more than it has room for, a letter no font has and a word wider than its
// column.
type overfull struct{ sample.Book }

func (overfull) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	of := []leaves.Block{leaves.Facts{Rows: [][2]string{{"Letter", "\u4e00"}}}, leaves.Say{Words: []string{strings.Repeat("w", 200)}}, leaves.Draw{What: func(leaves.Room) []leaves.Mark { return nil }, Low: 3000}, leaves.Grid{Across: 1, Cards: []leaves.Card{{Name: "Small", Says: []string{strings.Repeat("far too long ", 200)}}}}}
	return leaves.Leaf{Title: "Too much", Wide: []leaves.Column{{Share: 1, Blocks: of}}, Tall: of}, true
}

// What does not fit is told, so that a test finds it.
func TestWhatDoesNotFitIsTold(t *testing.T) {
	t.Parallel()
	d := leafkit.Desk(overfull{}, &testkit.Kept[dials.Set]{})
	d.ShowTile(0)
	cut := strings.Join(leaf.Shown(d, painter(t, surface.Portrait), "").Cut, "; ")
	for _, want := range []string{"a column that needs", "a letter the font has not", "wwww", "far too long"} {
		if !strings.Contains(cut, want) {
			t.Errorf("%q does not say %q", cut, want)
		}
	}
}

// labels is a page of facts whose labels grow a letter at a time, so that one of them all but meets its value.
type labels struct{ sample.Book }

func (labels) Leaf(leaves.Link, dials.Set) (leaves.Leaf, bool) {
	const shortest, longest = 60, 130
	var of leaves.Facts
	for n := shortest; n < longest; n += 5 {
		of.Rows = append(of.Rows, [2]string{strings.Repeat("nib ", n/4) + strings.Repeat("i", n%4), "78.5%"})
	}
	return leaves.Leaf{Title: "Labels", Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{of}}}, Tall: []leaves.Block{of}}, true
}

// A label too long for the row goes on under itself and never meets its value.
func TestALabelLeavesRoomForItsValue(t *testing.T) {
	t.Parallel()
	d := leafkit.Desk(labels{}, &testkit.Kept[dials.Set]{})
	d.ShowTile(0)
	for _, l := range []surface.Layout{surface.Portrait, surface.Landscape} {
		if cut := leaf.Shown(d, painter(t, l), "").Cut; len(cut) > 0 {
			t.Errorf("%v: %q", l, cut)
		}
	}
}

// A tap does what the place it is in does: a row opens its thing, a button of the list turns it, a
// country is the one under the pen.
func TestTaps(t *testing.T) {
	t.Parallel()
	p := painter(t, surface.Portrait)
	d := leafkit.Desk(sample.Book{}, &testkit.Kept[dials.Set]{})
	tap := func(at image.Point) {
		t.Helper()
		drawn := leaf.Shown(d, p, "")
		for _, s := range drawn.Spots {
			if at.In(s.Box) && s.Act == leaf.Does {
				leaf.Answer(d, drawn.Acts[s.At](at))
				return
			}
		}
		t.Fatalf("nothing answers at %v", at)
	}
	last := func() image.Point {
		drawn := leaf.Shown(d, p, "")
		var box image.Rectangle
		for _, s := range drawn.Spots {
			if s.Act == leaf.Does && s.Box.Max.X >= box.Max.X && s.Box.Max.Y >= box.Max.Y {
				box = s.Box
			}
		}
		return box.Min.Add(box.Size().Div(2))
	}
	d.ShowTile(0)
	tap(last()) // the arrow on
	if from := d.Page().From; from == 0 {
		t.Error("the list stays on its first page")
	}
	tap(image.Pt(300, 200))
	if at := d.Page(); at.View != sample.Thing || at.ID != "21" {
		t.Errorf("the first row opens %+v", at)
	}
	d.Do(leaves.To(leaves.At(sample.Charts, sample.World, "")))
	drawn := leaf.Shown(d, p, "")
	lands := drawn.Spots[0]
	at := lands.Box.Min
	for !drawn.Acts[lands.At](at).Does() {
		if at.X += 10; at.X >= lands.Box.Max.X {
			at = image.Pt(lands.Box.Min.X, at.Y+10)
		}
	}
	tap(at)
	if at := d.Page(); at.View != sample.Thing {
		t.Errorf("a country opens %+v", at)
	}
}
