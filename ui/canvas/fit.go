package canvas

import (
	"image"
	"image/draw"

	xdraw "golang.org/x/image/draw"

	"remarkablepro-common/ui/theme"
)

// Fit is img cut to size's shape about its centre and scaled to size: a
// picture filling its space on the page, as a newspaper crops one. An empty
// picture gives a white one.
func Fit(img image.Image, size image.Point) *image.RGBA {
	out := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(out, out.Bounds(), image.NewUniform(theme.White), image.Point{}, draw.Src)
	b := img.Bounds()
	if b.Empty() || size.X <= 0 || size.Y <= 0 {
		return out
	}
	crop := b
	if b.Dx()*size.Y > b.Dy()*size.X {
		w := b.Dy() * size.X / size.Y
		crop = image.Rect(b.Min.X+(b.Dx()-w)/2, b.Min.Y, b.Min.X+(b.Dx()-w)/2+w, b.Max.Y)
	} else {
		h := b.Dx() * size.Y / size.X
		crop = image.Rect(b.Min.X, b.Min.Y+(b.Dy()-h)/2, b.Max.X, b.Min.Y+(b.Dy()-h)/2+h)
	}
	xdraw.BiLinear.Scale(out, out.Bounds(), img, crop, draw.Over, nil)
	return out
}
