package writing

import (
	"image"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Ink drawn small stays within its place, is no larger than asked for and stands in the
// middle or at the left; none leaves the place as it was.
func TestInkDrawnSmall(t *testing.T) {
	t.Parallel()
	const across, soft = 100, 4 // units of ink; pixels of the round ends of a line
	line := []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 10, Y: 50, W: 2}, {X: 10 + across, Y: 50, W: 2}})}
	place := image.Rect(100, 100, 500, 200)
	for name, c := range map[string]struct {
		most        float64
		middled     bool
		left, right int
	}{
		"in the middle": {1, true, 250, 350}, "at the left": {1, false, 100, 200}, "half as large": {.5, true, 275, 325}, "as large as there is room for": {9, true, 100, 500},
	} {
		img := image.NewRGBA(image.Rect(0, 0, 600, 300))
		end := Small(img, line, ink.Whole, place, c.most, c.middled)
		var seen image.Rectangle
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] != 0 {
				x, y := i%img.Stride/4, i/img.Stride
				seen = seen.Union(image.Rect(x, y, x+1, y+1))
			}
		}
		near := func(a, b int) bool { return a-b <= soft && b-a <= soft }
		if !seen.In(place) || !near(seen.Min.X, c.left) || !near(seen.Max.X, c.right) || !near(end, c.right) {
			t.Errorf("%s: drawn in %v, ending at %d", name, seen, end)
		}
	}
	if end := Small(image.NewRGBA(place), nil, ink.Whole, place, 1, true); end != place.Min.X {
		t.Errorf("no ink ends at %d", end)
	}
}

// All that was written in a box shows in one that is smaller; nothing is ever drawn larger.
func TestInkFitsItsBox(t *testing.T) {
	t.Parallel()
	area := image.Rect(100, 100, 500, 300)
	to := func(x, y float64) []ink.Stroke {
		return []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: x, Y: y}})}
	}
	for name, c := range map[string]struct {
		of   []ink.Stroke
		want float64
	}{"nothing": {nil, 1}, "a little": {to(20, 20), 1}, "too wide": {to(800, 20), .5}, "too tall": {to(20, 800), .25}} {
		if got := Fitted(c.of, area); got > c.want || got < c.want*.99 { // a stroke has a little room about it
			t.Errorf("%s is drawn %v as large, not %v", name, got, c.want)
		}
	}
}

// A box with lines to write on has that many; typed words take their place.
func TestABoxWithLines(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	box := Box{Sheet: Sheet{Area: image.Rect(0, 0, 400, 300), Scale: 1}, Look: BoxLook{Px: 40, Step: 50, Most: 3, Inside: 20, Lines: 2}}
	rules := func(w ink.Words) (n int) {
		c := canvas.NewWhite(fonts, 400, 300)
		box.Fill(c.Img, fonts, w, box.Area)
		for y := range 300 {
			long := true
			for x := 20; x < 380; x++ {
				long = long && c.Img.RGBAAt(x, y) == theme.Black
			}
			if long {
				n++
			}
		}
		return n
	}
	if n := rules(ink.Words{}); n != 2 {
		t.Errorf("%d lines to write on", n)
	}
	if n := rules(ink.Words{Typed: "words"}); n != 0 {
		t.Errorf("%d lines behind what was typed", n)
	}
}
