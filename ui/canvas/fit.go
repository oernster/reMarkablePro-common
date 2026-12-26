package canvas

import (
	"image"
	"image/draw"

	xdraw "golang.org/x/image/draw"

	"remarkablepro-common/ui/theme"
)

// middle is the share, in hundredths, of the height cut away that comes off
// the top when a picture is cut about its centre.
const middle = 50

// Inside is the largest size of size's shape that fits room, so a picture is
// shown whole: Fit cuts nothing off one given it. An empty size stays empty.
func Inside(size, room image.Point) image.Point {
	if size.X <= 0 || size.Y <= 0 {
		return image.Point{}
	}
	if size.X*room.Y > size.Y*room.X {
		return image.Pt(room.X, max(1, room.X*size.Y/size.X))
	}
	return image.Pt(max(1, room.Y*size.X/size.Y), room.Y)
}

// Whole is img scaled whole to the largest size room lets it be.
func Whole(img image.Image, room image.Point) image.Image {
	return Fit(img, Inside(img.Bounds().Size(), room))
}

// Fit is img cut to size's shape about its centre and scaled to size: a
// picture filling its space on the page, as a newspaper crops one. An empty
// picture gives a white one.
func Fit(img image.Image, size image.Point) *image.RGBA { return FitFrom(img, size, middle) }

// FitFrom is Fit with above hundredths of the height cut away taken off the
// top and the rest off the foot, so a tall picture can keep more of its top. A
// wide one is cut about its centre as before.
func FitFrom(img image.Image, size image.Point, above int) *image.RGBA {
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
		top := b.Min.Y + (b.Dy()-h)*above/100
		crop = image.Rect(b.Min.X, top, b.Max.X, top+h)
	}
	xdraw.BiLinear.Scale(out, out.Bounds(), img, crop, draw.Over, nil)
	return out
}
