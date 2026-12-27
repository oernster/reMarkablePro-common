package atlas_test

import (
	"image"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Words stand in the first place that is clear, else round their thing, never in a place taken nor
// nearer to another thing while there is one that is not; with no room at all they are cut.
func TestWordsBesideAThing(t *testing.T) {
	const px = 34
	at := [2]float64{500, 500}
	right, left := atlas.Beside{X: 24, Y: 12, Anchor: canvas.Start}, atlas.Beside{X: -24, Y: 12, Anchor: canvas.End}
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		room := image.Rect(200, 200, 900, 800)
		put := func(c *atlas.Crowd, first ...atlas.Beside) image.Rectangle {
			s := p.Blank()
			before := len(c.Taken)
			s.Beside(c, "0.012", at, px, canvas.SansBold, first...)
			if len(s.Cut) > 0 || len(c.Taken) != before+1 {
				f.Fatalf("the words are cut: %v", s.Cut)
			}
			return c.Taken[before]
		}
		if got := put(&atlas.Crowd{Room: room}, right, left); got.Min.X != 524 {
			f.Errorf("with all clear they stand at %v", got)
		}
		if got := put(&atlas.Crowd{Room: room}, atlas.Beside{Y: -30, Anchor: canvas.Middle}); (got.Min.X+got.Max.X)/2 != 500 {
			f.Errorf("over the thing they stand at %v", got)
		}
		wall := image.Rect(520, 200, 540, 800)
		if got := put(&atlas.Crowd{Room: room, Taken: []image.Rectangle{wall}}, right, left); got.Max.X > 477 || got.Max.X < 475 {
			f.Errorf("with the right taken they stand at %v", got)
		}
		line := [][2]float64{{600, 200}, {600, 800}}
		if got := put(&atlas.Crowd{Room: room, Lines: [][][2]float64{line}}, right, left); got.Max.X > 500 {
			f.Errorf("a line goes through them at %v", got)
		}
		across := [][2]float64{{200, 495}, {900, 495}}
		if got := put(&atlas.Crowd{Room: room, Lines: [][][2]float64{across}}, right, left); got.Min.Y < 495 && got.Max.Y > 495 {
			f.Errorf("a level line goes through them at %v", got)
		}
		if got := put(&atlas.Crowd{Room: room, Points: [][2]float64{at, {650, 500}}}, right, left); got.Min.X > 500 {
			f.Errorf("they stand by another thing at %v", got)
		}
		// Lines everywhere: they lie on the least of them and are said all the same.
		var many [][][2]float64
		for x := 200.0; x < 900; x += 20 {
			many = append(many, [][2]float64{{x, 200}, {x, 800}})
		}
		put(&atlas.Crowd{Room: room, Lines: many}, right)
		s := p.Blank()
		if s.Beside(&atlas.Crowd{Room: image.Rect(480, 480, 500, 500)}, "0.012", at, px, canvas.SansBold, right); len(s.Cut) != 1 {
			f.Error("words with no room are not said to be cut")
		}
	})
}

// A chart draws the reader's own point over the other, its curve and where that ends; all it says
// has a place.
func TestAChart(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const steps = 4
		of := words.Chart{
			Title: "Flow in mL/s, against radius in mm", Across: words.ScaleOf(0, 1, steps, ""), Up: words.ScaleOf(0, 200, steps, "%"),
			Edge: words.Edge{At: .75, Words: "from here the law fails"},
		}
		for x := 0.0; x <= .75; x += .05 {
			of.Curve = append(of.Curve, [2]float64{x, 200 * x})
		}
		own := words.ChartPoint{At: [2]float64{.5, 100}, Says: "100", Own: true}
		at := atlas.Charted{Box: image.Rect(300, 300, 1100, 700), Title: atlas.Column{X: 100, Room: 1000, TitleY: 270}}
		scales := atlas.Scales{Box: at.Box, Across: of.Across, Up: of.Up}
		if got := scales.To(own.At); got != [2]float64{700, 500} {
			f.Errorf("the middle of the scales stands at %v", got)
		}
		for name, points := range map[string][]words.ChartPoint{"none": nil, "one": {own}, "two on each other": {own, {At: own.At, Says: "100"}}} {
			of.Points = points
			s := p.Blank()
			s.Chart(of, at)
			if len(s.Cut) > 0 {
				f.Errorf("%s: %v is cut", name, s.Cut)
			}
			want := theme.Own
			if len(points) == 0 {
				want = theme.Black
			}
			if got := s.Img.RGBAAt(700, 500); got != want {
				f.Errorf("%s: the middle is %v", name, got)
			}
			red := false
			for y := at.Box.Min.Y; y < at.Box.Max.Y; y++ {
				red = red || s.Img.RGBAAt(900, y) == theme.Own
			}
			if !red {
				f.Errorf("%s: the edge is not drawn", name)
			}
		}
		of.Edge, of.Points = words.Edge{}, []words.ChartPoint{{At: own.At, Says: "100"}}
		s := p.Blank()
		if s.Chart(of, at); s.Img.RGBAAt(700, 500) != theme.Other || s.Img.RGBAAt(900, 690) == theme.Own {
			f.Error("another's point is not in its colour or an edge with no words is drawn")
		}
	})
}
