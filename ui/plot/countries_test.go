package plot

import (
	"image/color"
	"testing"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// land is a square of degrees from its south-west corner.
func land(west, south, side int16) geography.Ring {
	const u = geography.UnitsPerDegree
	w, s, d := west*u, south*u, side*u
	return geography.NewRing([]geography.Point{{X: w, Y: s}, {X: w + d, Y: s}, {X: w + d, Y: s + d}, {X: w, Y: s + d}})
}

// The lands in view are filled with their own colours and answered; one with no pixel of the map
// is not. The largest piece of a land is encircled, its island left alone.
func TestCountriesOnAMap(t *testing.T) {
	t.Parallel()
	const side, border = 200, 2
	rings := geography.Rings{land(0, 0, 8), land(16, 16, 2), land(100, 60, 5)}
	of := countries.NewOutlines(rings, []countries.Land{{Code: "a", Land: rings.Land([]int{0, 1})}, {Code: "b", Land: rings.Land([]int{2})}})
	part := geography.Extent{West: -2, South: -2, East: 20, North: 20, Squeeze: 1}
	c := canvas.New(nil, side, side)
	r := c.Img.Rect
	c.Fill(r, theme.White)
	drawn := Countries(c, r, part.On(part.Whole(), side, side), of, border, func(code string) color.RGBA {
		return map[string]color.RGBA{"a": theme.Red, "b": theme.Blue}[code]
	})
	if len(drawn) != 1 || drawn[0].Code != "a" {
		t.Fatalf("%d lands are in view", len(drawn))
	}
	frame := part.On(part.Whole(), side, side)
	at := func(lon, lat float64) color.RGBA {
		x, y := frame.Pixel(geography.Place{Lon: lon, Lat: lat})
		return c.Img.RGBAAt(int(x), int(y))
	}
	const in = 0.35 // degrees from an edge: past a border, within a thick line
	if at(4, 4) != theme.Red || at(in, 4) != theme.Red || at(17, 17) != theme.Red || at(12, 12) != theme.White {
		t.Errorf("the land is %v, its edge %v, its island %v and the sea %v", at(4, 4), at(in, 4), at(17, 17), at(12, 12))
	}
	Encircle(c, r, DrawnLand{}) // one with no shape changes nothing
	Encircle(c, r, DrawnLand{Shape: Shape{nil}})
	if at(in, 4) != theme.Red {
		t.Error("a land with no shape is drawn")
	}
	speck := DrawnLand{Shape: Shape{Line{{150, 20}}}}
	Encircle(c, r, speck)
	if c.Img.RGBAAt(150, 20) != theme.Black || c.Img.RGBAAt(150, 30) != theme.White {
		t.Error("a land of one pixel has no mark")
	}
	Encircle(c, r, drawn[0])
	if at(in, 4) != theme.Black || at(4, 4) != theme.Red || at(16+in, 17) != theme.Red {
		t.Errorf("encircled, its edge is %v, its middle %v and the edge of its island %v", at(in, 4), at(4, 4), at(16+in, 17))
	}
}
