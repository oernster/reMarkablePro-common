package atlas

import (
	"image"
	"image/color"
	"testing"

	"remarkablepro-common/domain/cutaway"
	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Every pattern is drawn apart from the others; one with no marks is its colour alone.
func TestEveryPatternIsItsOwn(t *testing.T) {
	t.Parallel()
	seen := map[string]cutaway.Pattern{}
	for _, of := range cutaway.Patterns {
		fill, looks := Patterned(theme.Yellow, of, 1), ""
		for y := range PatternSquare {
			for x := range PatternSquare {
				looks += map[bool]string{true: "#", false: "."}[fill(float64(x)+.5, float64(y)+.5) == theme.Black]
			}
		}
		if other, there := seen[looks]; there {
			t.Errorf("%s looks as %s does", of, other)
		}
		seen[looks] = of
	}
}

// A stage keeps to its room; its surface has a hole, its lines go on their way or stay.
func TestACutawayIsDrawnInItsRoom(t *testing.T) {
	t.Parallel()
	const over = 16 // how far the casing of an arrow may go out
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	s := New(For(surface.Landscape), fonts, screens.About{}, Firsts{}).Blank()
	of := cutaway.Stage{
		Surfaces: []cutaway.Surface{{Colour: "00ffff", Pattern: "waves", Shapes: []outlines.Shape{{
			Outline: []outlines.Point{{0, 0}, {30, 0}, {30, 20}, {0, 20}}, Holes: [][]outlines.Point{{{12, 8}, {18, 8}, {18, 12}, {12, 12}}},
		}}}},
		Lines: []cutaway.Line{
			{Colour: "ff0000", Style: "steam", Points: []outlines.Point{{3, 3}, {27, 3}}},
			{Colour: "ffffff", Style: "water", Points: []outlines.Point{{3, 17}, {15, 17}, {27, 17}}},
			{Colour: "000000", Style: cutaway.Thin, Points: []outlines.Point{{1, 1}, {1, 19}}},
		},
	}
	by := CutLines{"steam": {Width: 5, Casing: 11, Waves: true}, "water": {Width: 5, Casing: 11}, cutaway.Thin: {Width: 2.5, Dashes: screens.Dashes{On: 12, Off: 10}}}
	r := image.Rect(400, 300, 1300, 900)
	at := s.Cutaway(&of, r, 1, by)
	if hole := at(outlines.Point{15, 10}); s.Img.RGBAAt(int(hole[0]), int(hole[1])) != theme.White {
		t.Error("the hole is filled")
	}
	if tip := at(outlines.Point{26.6, 3}); s.Img.RGBAAt(int(tip[0]), int(tip[1])) != theme.Red {
		t.Error("the steam has no head")
	}
	by.Draw(s.Canvas, "water", [][2]float64{{600, 500}, {700, 500}}, theme.Blue, 1)
	if s.Img.RGBAAt(640, 500) != theme.Blue {
		t.Error("a line of its own is not drawn")
	}
	b := s.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !image.Pt(x, y).In(r.Inset(-over)) && s.Img.RGBAAt(x, y) != theme.White {
				t.Fatalf("it leaves its room at %d, %d", x, y)
			}
		}
	}
}

// An app fills its surfaces with patterns of its own, by what each stands for. A line that stays ends in
// no head whatever its style; a stream has its colour inside black.
func TestACutawayWithPatternsOfAnApp(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	s := New(For(surface.Landscape), fonts, screens.About{}, Firsts{}).Blank()
	of := cutaway.Stage{
		Frame:    [4]float64{0, 0, 40, 40},
		Surfaces: []cutaway.Surface{{Role: "drink", Shapes: []outlines.Shape{{Outline: []outlines.Point{{0, 0}, {40, 0}, {40, 40}, {0, 40}}}}}},
		Lines: []cutaway.Line{
			{Colour: "ff0000", Style: "thread", Points: []outlines.Point{{5, 10}, {35, 10}}},
			{Colour: "00ffff", Style: "stream", Points: []outlines.Point{{5, 20}, {35, 20}}},
			{Colour: "000000", Style: "stream", Points: []outlines.Point{{5, 30}, {35, 30}}},
		},
	}
	by := CutLines{"thread": {Width: 6, Casing: 14, Still: true}, "stream": {Width: 30, Core: 22, Thread: 4, Dashes: screens.Dashes{On: 20, Off: 20}}}
	at := s.CutawayIn(&of, image.Rect(400, 300, 1200, 1100), 1, by, func(v cutaway.Surface) func(x, y float64) color.RGBA {
		return func(float64, float64) color.RGBA {
			return map[string]color.RGBA{"drink": theme.Yellow}[v.Role]
		}
	})
	has := func(what string, x, y float64, down int, want color.RGBA) {
		p := at(outlines.Point{x, y})
		if got := s.Img.RGBAAt(int(p[0]), int(p[1])+down); got != want {
			t.Errorf("%s is %v, not %v", what, got, want)
		}
	}
	has("the drink", 2, 2, 0, theme.Yellow)
	has("the line that stays", 20, 10, 0, theme.Red)
	has("beside the line", 20, 10, 5, theme.White)
	has("where a head would be", 34, 10, 9, theme.Yellow)
	has("the edge of the stream", 20, 20, 13, theme.Black)
	has("the stream", 20, 20, 7, theme.Cyan)
	seen := map[color.RGBA]bool{}
	for x := range 100 {
		for _, y := range []float64{20, 30} {
			p := at(outlines.Point{10 + float64(x)/5, y})
			seen[s.Img.RGBAAt(int(p[0]), int(p[1]))] = true
		}
	}
	if !seen[theme.Blue] || !seen[theme.White] {
		t.Errorf("the threads are of %v", seen)
	}
}
