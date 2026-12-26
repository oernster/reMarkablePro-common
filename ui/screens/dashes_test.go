package screens

import (
	"math"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// A dashed line runs on round its corner with its spaces left white; one that ends at
// a point that is no number stops there.
func TestADashedLine(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	c := canvas.NewWhite(fonts, 120, 120)
	Dashed(c, [][2]float64{{10, 10}, {60, 10}, {60, 110}, {math.NaN(), 0}}, 4, Dashes{On: 20, Off: 10}, theme.Black)
	Dashed(c, nil, 4, Dashes{On: 20, Off: 10}, theme.Black)
	for at, dark := range map[[2]int]bool{{20, 10}: true, {35, 10}: false, {50, 10}: true, {60, 15}: false, {60, 30}: true, {60, 45}: false, {90, 90}: false} {
		if got := c.Img.RGBAAt(at[0], at[1]) == theme.Black; got != dark {
			t.Errorf("at %v it is drawn: %v", at, got)
		}
	}
}

// A dot is its colour inside and its edge's round it.
func TestADot(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	c := canvas.NewWhite(fonts, 60, 60)
	Dot(c, [2]float64{30, 30}, 20, 5, theme.Red, theme.Black)
	if in, edge, out := c.Img.RGBAAt(30, 30), c.Img.RGBAAt(12, 30), c.Img.RGBAAt(5, 30); in != theme.Red || edge != theme.Black || out != theme.White {
		t.Errorf("it is %v, %v, %v", in, edge, out)
	}
}
