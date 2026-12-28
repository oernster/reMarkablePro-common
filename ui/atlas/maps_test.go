package atlas_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

// field is a chart of three countries, a degree 100 pixels: a tall one whose middle lies close
// to that of the narrow one beside it and a speck in the sea.
func field(counts map[string]int) words.MapChart {
	box := func(west, south, east, north float64) geography.Ring {
		x0, y0 := geography.Place{Lon: west, Lat: south}.Units()
		x1, y1 := geography.Place{Lon: east, Lat: north}.Units()
		w, s, e, n := int16(x0), int16(y0), int16(x1), int16(y1)
		return geography.NewRing([]geography.Point{{X: w, Y: s}, {X: e, Y: s}, {X: e, Y: n}, {X: w, Y: n}})
	}
	rings := geography.Rings{box(1, 1, 1.4, 5), box(1.4, 2.7, 1.7, 3.3), box(8, 3, 8.1, 3.1)}
	var lands []countries.Land
	for i, code := range []string{"TALL", "THIN", "SPECK"} {
		lands = append(lands, countries.Land{Code: code, Land: rings.Land([]int{i})})
	}
	extent := geography.Extent{West: 0, South: 0, East: 10, North: 6, Squeeze: 1}
	return words.MapChart{Frame: extent.On(extent.Whole(), 1000, 600), Outlines: countries.NewOutlines(rings, lands), Counts: counts}
}

// A country's number moves over where another stands on its middle; one too narrow for a number
// is told of; the thick border goes round the country it is asked for alone.
func TestNumbersOnAMap(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		r := image.Rect(100, 200, 1100, 800)
		of := field(map[string]int{"TALL": 1, "THIN": 7, "SPECK": 3})
		s := p.Head(words.Head{Title: "A map"})
		lands := s.Mapped(r, of, atlas.NearBorder, func(string) color.RGBA { return theme.Yellow })
		if len(lands) != 3 {
			f.Fatalf("%d countries are drawn", len(lands))
		}
		if left := s.MapNumbers(r, of, lands, 30); !slices.Equal(left, []string{"SPECK"}) {
			f.Errorf("%q have no number", left)
		}
		if left := s.MapNumbers(r, of, lands, 1); len(left) != 0 {
			f.Errorf("%q have no number, however narrow", left)
		}
		tight := of
		tight.Counts = map[string]int{"TALL": 1, "THIN": 7, "SPECK": 1234567}
		if left := s.MapNumbers(r, tight, lands, 1); !slices.Equal(left, []string{"SPECK"}) {
			f.Errorf("%q have no room on their country", left)
		}
		if left := s.NumberEvery(r, tight, lands); len(left) != 0 {
			f.Errorf("%q have no number near them", left)
		}
		tight.Counts = map[string]int{"SPECK": 1}
		if left := s.NumberEvery(r, tight, nil); len(left) != 0 {
			f.Errorf("%q are out of view", left)
		}
		white := func(x, y int) bool { return s.Img.RGBAAt(r.Min.X+x, r.Min.Y+y) == theme.White }
		beside := image.Pt(100-atlas.NearBorder, 150) // left of the tall one's border
		if !white(beside.X, beside.Y) {
			f.Error("the border is thick before it is asked for")
		}
		s.Encircled(r, lands[0])
		if white(beside.X, beside.Y) {
			f.Error("the border is not thick")
		}
		if white(810, 295) || !white(800-atlas.NearBorder, 295) {
			f.Error("another border changed")
		}
	})
}

// The key of a map stands on one line of its room; one that cannot is told of.
func TestTheKeyOfAMap(t *testing.T) {
	tints := theme.Tints{{Least: 1, Col: theme.Yellow, Words: "one"}, {Least: 2, Col: theme.Red, Words: "two or more"}, {Col: theme.White, Words: "none"}}
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		for room, cut := range map[int]bool{1000: false, 600: false, 300: true} {
			s := p.Head(words.Head{Title: "A key"})
			s.TintKey(tints, 100, 400, room)
			if (len(s.Cut) > 0) != cut {
				f.Errorf("in %d pixels %q are cut", room, s.Cut)
			}
		}
	})
}
