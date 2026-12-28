package sample

import (
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/geography"
)

// The countries of the map: squares of land side by side with a third far off.
const (
	West  = "WE"
	East  = "EA"
	South = "SO"
)

var extent = geography.Extent{West: -10, South: -10, East: 90, North: 50, Squeeze: 1, MostZoom: 3}

func outlines() *countries.Outlines {
	square := func(west, south, side int16) geography.Ring {
		const u = geography.UnitsPerDegree
		w, s, d := west*u, south*u, side*u
		return geography.NewRing([]geography.Point{{X: w, Y: s}, {X: w + d, Y: s}, {X: w + d, Y: s + d}, {X: w, Y: s + d}})
	}
	rings := geography.Rings{square(0, 0, 30), square(30, 5, 20), square(70, 0, 10), square(5, 5, 10)}
	return countries.NewOutlines(rings, []countries.Land{
		{Code: West, Land: rings.Land([]int{0, 3})}, {Code: East, Land: rings.Land([]int{1})}, {Code: South, Land: rings.Land([]int{2})},
	})
}

func chart(view string) (leaves.Leaf, bool) {
	switch view {
	case "":
		return plotted(), true
	case Timeline:
		return timeline(), true
	case World:
		return world(), true
	}
	return leaves.Leaf{}, false
}

func plotted() leaves.Leaf {
	curve := leaves.Charted(leaves.Axes{X: [2]float64{0, 10}, Y: [2]float64{0, 50}, XTicks: []float64{0, 5, 10}, YTicks: leaves.Ticks(50, 5), XName: "time in minutes", YName: "warmth", SayY: leaves.With("°C")},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			out = append(out, leaves.Poly{At: c.Line(40, func(x float64) float64 { return x * x }), Edge: 6, Ink: leaves.Red},
				leaves.Poly{At: c.Line(1, func(x float64) float64 { return x }), Edge: 5, Dash: [2]float64{20, 10}})
			for i, of := range []leaves.Shape{leaves.Round, leaves.Square, leaves.Up, leaves.Down, leaves.Diamond, leaves.Crossed} {
				at := c.At(float64(i+1), 45)
				out = append(out, leaves.Dot(at[0], at[1], of, leaves.Yellow, 14)...)
			}
			at := c.At(5, 25)
			return append(out, leaves.Text{Words: "25 °C", X: at[0], Y: at[1], Px: 34, Looks: leaves.Bold, Halo: true})
		})
	bare := leaves.Charted(leaves.Axes{X: [2]float64{0, 1}, Y: [2]float64{0, 1}, Left: 60, XTicks: []float64{0}, YTicks: []float64{0}}, func(leaves.Chart, leaves.Room) []leaves.Mark { return nil })
	var narrow, few []leaves.Year
	for y := 1961; y <= 2024; y++ {
		narrow = append(narrow, leaves.Year{Year: y, Value: float64((y - 1950) * 100), Estimate: y%7 == 0})
	}
	for y := 2020; y <= 2024; y++ {
		few = append(few, leaves.Year{Year: y, Value: float64(y - 2020)})
	}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Red}, Words: "a value", End: "9"}, {Fill: leaves.Fill{Hue: leaves.White, Pattern: "up"}, Words: "an estimate"}}}
	years := []leaves.Block{leaves.Draw{What: leaves.Years(narrow, leaves.Red, 1961, 2024, 1990)}, leaves.Draw{What: leaves.Years(few, leaves.Cyan, 2020, 2024), Low: 240, Most: 300}, leaves.Draw{What: leaves.Boxed(bare), Low: 200, Most: 220}, key}
	return leaves.Leaf{
		Title: "Charts", Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: curve}}}, {Share: 1, Blocks: years}}, Tall: append([]leaves.Block{leaves.Draw{What: curve, Low: 500, Weight: 2}}, years...),
		Foot: []leaves.Button{{Label: "The line of time", Act: leaves.To(leaves.At(Charts, Timeline, ""))}, {Label: "The world", Act: leaves.To(leaves.At(Charts, World, ""))}},
	}
}

func timeline() leaves.Leaf {
	when := func(years ...int) (out []leaves.Dated) {
		for i, y := range years {
			out = append(out, leaves.Dated{Year: y, Listed: i == 1, Act: leaves.To(at(i + 1))})
		}
		return out
	}
	line := leaves.Timeline{
		Pace: dates.Pace{{From: -500, To: 1500, Step: 500, Share: 40}, {From: 1500, To: 2000, Step: 100, Share: 60}}, Marked: []int{2000}, Left: 340,
		Bands: []leaves.Band{{Name: "Making", Of: when(-500, 1510, 1511, 1512, 1800)}, {Name: "Trade and the law of it", Of: when(1600, 1700, 2000)}, {Name: "Nothing"}},
	}
	of := []leaves.Block{leaves.Draw{What: line.Draw}}
	return leaves.Leaf{Title: "The line of time", Middle: back(Charts), Wide: []leaves.Column{{Share: 1, Blocks: of}}, Tall: of}
}

func world() leaves.Leaf {
	drawn := func(r leaves.Room) []leaves.Mark {
		return []leaves.Mark{leaves.Lands{
			W: r.W, H: r.H, Extent: extent, Of: outlines(), Edge: 3, Fills: map[string]leaves.Fill{West: {Hue: leaves.Green, Pattern: "cross"}, East: {Hue: leaves.Red}},
			Acts: map[string]leaves.Act{West: leaves.To(at(1)), East: leaves.To(at(2))},
		}}
	}
	closer := func(r leaves.Room) []leaves.Mark {
		return leaves.Shifted([]leaves.Mark{
			leaves.Lands{W: r.W, H: r.H, Extent: extent, View: geography.View{Middle: geography.Place{Lon: 40, Lat: 15}, Zoom: 1}, Of: outlines(), Edge: 3},
			leaves.Disc{X: r.W / 2, Y: r.H / 2, R: 24, Fill: leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}, Edge: 4},
			leaves.Photo{Picture: Shot, X: 10, Y: 10, W: 100, H: 80}, leaves.Text{Words: "a very long name for a place", X: 10, Y: 130, Px: 40, Least: 30, Room: 480}, leaves.Tap{X: 10, Y: 10, W: 100, H: 80, Act: leaves.To(at(3))},
		}, 0, 0)
	}
	labels := []leaves.Label{{Words: "The shell", To: [2]float64{300, 80}}, {Words: "What is inside of it", To: [2]float64{320, 90}}, {Words: "The tail", Right: true, To: [2]float64{420, 200}}}
	parts := func(r leaves.Room) []leaves.Mark { return leaves.Named(r, labels, 10, r.H-10, 200) }
	molecule := leaves.Molecule{Atoms: []leaves.Atom{{Sign: "C", Marked: true}, {Sign: "O", X: 1.2}, {Sign: "H", X: -.6, Y: .9}, {Sign: "Xe", X: -.6, Y: -.9}}, Bonds: []leaves.Bond{{A: 0, B: 1, Order: 2}, {A: 0, B: 2, Order: 1}, {A: 0, B: 3, Order: 1}}}
	left := []leaves.Block{leaves.Draw{What: drawn, Low: 380}, leaves.Draw{What: closer, Low: 380}}
	right := []leaves.Block{leaves.Draw{What: parts, Low: 280, Most: 300}, leaves.Draw{What: molecule.Draw, Low: 200}, leaves.Draw{What: small(molecule), Low: 110, Most: 120}}
	return leaves.Leaf{Title: "The world", Middle: back(Charts), Wide: []leaves.Column{{Share: 1.4, Blocks: left}, {Share: 1, Blocks: right}}, Tall: append(left, right...)}
}

// small is a molecule too small for its letters.
func small(m leaves.Molecule) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		r.W = math.Min(r.W, 200)
		return m.Draw(r)
	}
}

func experiment(dial leaves.Reckoner) leaves.Leaf {
	sugar, water := dial.In(Sugar), dial.In(Water)
	share := "nothing is weighed"
	if all := sugar + water; all > 0 {
		share = leaves.Num(100*sugar/all) + "%"
	}
	of := []leaves.Block{
		leaves.Settings{Rows: [][]leaves.Setting{{dial.Setting(Sugar, "Sugar", leaves.With("g")), dial.Setting(Water, "Water", leaves.With("g"))}}},
		leaves.Big{Label: "Share of sugar", Value: share},
	}
	return leaves.Leaf{Title: "Laboratory", Wide: []leaves.Column{{Share: 1, Blocks: of}}, Tall: of, Foot: []leaves.Button{{Label: "Reset", Act: leaves.Reset(Sugar, Water)}, {Label: "Things", Act: leaves.To(leaves.At(Things, "", ""))}}}
}
