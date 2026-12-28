package plot

import (
	"image"
	"image/color"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// DrawnLand is a land in view with its shape on the map.
type DrawnLand struct {
	*countries.Land
	Shape Shape
}

// Countries draws the lands of a map as f shows them in r, each filled as fill says with a
// border round it; it answers those in view. The frame round r is the caller's.
func Countries(c canvas.Canvas, r image.Rectangle, f geography.Frame, of *countries.Outlines, border float32, fill func(code string) color.RGBA) []DrawnLand {
	view := f.Box()
	var lands []DrawnLand
	for i := range of.Lands {
		if l := &of.Lands[i]; view.Meets(l.Box) {
			lands = append(lands, DrawnLand{Land: l})
		}
	}
	canvas.Together(len(lands), func(i int) { lands[i].Shape = Trace(of.Rings, lands[i].Rings, f, r.Min) })
	bands := Bands(c.Img, r)
	canvas.Together(len(bands), func(i int) {
		b := bands[i]
		for _, l := range lands {
			b.Fill(l.Shape, fill(l.Code), image.Rectangle{})
			b.Outline(l.Shape, border)
		}
		b.Paint(theme.Black)
	})
	return lands
}

// Encircle draws the border of the largest piece of a land in r as a thick line; a land too small
// for the map to show has a mark where it lies.
func Encircle(c canvas.Canvas, r image.Rectangle, of DrawnLand) {
	const thick = 10
	var main Line
	most := -1
	for _, l := range of.Shape {
		if b := l.Box(); len(l) > 0 && b.Dx()*b.Dy() > most {
			main, most = l, b.Dx()*b.Dy()
		}
	}
	if main == nil {
		return
	}
	bands := Bands(c.Img, r)
	canvas.Together(len(bands), func(i int) {
		bands[i].Outline(Shape{main}, thick)
		bands[i].Paint(theme.Black)
	})
}
