package atlaskit

import (
	"image"
	"slices"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// The least size of a frame that is a picture's place rather than a button's.
const (
	boxWide = 200
	boxTall = 200
)

// Boxes holds a page to framing nothing that is not there: no frame as large as a picture's stands
// empty or has only a line of words in it. It is asked before Fits, which hands the frame back.
func (f Fit) Boxes(what string, d atlas.Drawn, pens ...image.Rectangle) {
	f.Helper()
	for _, r := range EmptyBoxes(d.Frame) {
		if slices.ContainsFunc(pens, r.In) {
			continue
		}
		f.Errorf("%s: the box at %v is empty", what, r)
	}
}

// EmptyBoxes are the black frames of a page, each at least as large as a picture's place, whose
// inside is white but for a part of its height that one line of words takes.
func EmptyBoxes(img *image.RGBA) (out []image.Rectangle) {
	black := func(x, y int) bool { return image.Pt(x, y).In(img.Rect) && img.RGBAAt(x, y) == theme.Black }
	// down is how far a line goes down from a place.
	down := func(x, y int) int {
		n := 0
		for black(x, y+n) {
			n++
		}
		return n
	}
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if !black(x, y) || black(x, y-1) {
				continue
			}
			from := x
			for black(x, y) && !black(x, y-1) {
				x++
			}
			if x-from < boxWide {
				continue
			}
			tall := min(down(from, y), down(x-1, y))
			r := image.Rect(from, y, x, y+tall)
			if tall >= boxTall && bare(img, r) {
				out = append(out, r)
			}
		}
	}
	return out
}

// bare reports whether the inside of a frame has a line under it and little or nothing in it.
func bare(img *image.RGBA, r image.Rectangle) bool {
	const edge, most = 8, 4 // the frame's own line; what is in it is less than a part in so many of its height
	in := r.Inset(edge)
	for x := in.Min.X; x < in.Max.X; x++ {
		if img.RGBAAt(x, r.Max.Y-1) != theme.Black {
			return false
		}
	}
	first, last := in.Max.Y, in.Min.Y
	for y := in.Min.Y; y < in.Max.Y; y++ {
		for x := in.Min.X; x < in.Max.X; x++ {
			if img.RGBAAt(x, y) != theme.White {
				first, last = min(first, y), y
				break
			}
		}
	}
	return last < first || last-first < in.Dy()/most
}
