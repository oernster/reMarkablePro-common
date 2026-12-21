package screens

import (
	"image"
	"math"

	"remarkablepro-common/ui/canvas"
)

// BannerLine is one line of text in a banner: its words, baseline, size
// and style.
type BannerLine struct {
	Text  string
	Y, Px int
	Style canvas.Style
}

// BannerLogo is where an app's mark sits at the left of its banner, its left
// edge at left: as tall as the banner's text as drawn, from the top of the
// title's ink to the foot of the subtitle's, as wide as the mark's own shape
// makes it at that height.
func BannerLogo(c canvas.Canvas, mark image.Image, left int, title, subtitle BannerLine) image.Rectangle {
	above, _ := c.StyledInk(title.Text, title.Px, title.Style)
	_, below := c.StyledInk(subtitle.Text, subtitle.Px, subtitle.Style)
	top := title.Y - above
	height := subtitle.Y + below - top
	b := mark.Bounds()
	width := int(math.Round(float64(height) * float64(b.Dx()) / float64(b.Dy())))
	return Rect(left, top, width, height)
}

// solidAlpha is the least alpha (of 0xffff) a pixel needs to count as part
// of a logo's mark: half, so the faint stray pixels some artwork carries
// around its shape are left out (measured on both apps' logos: InkBoard's
// is solid only from 109 to 1140 across its 1254 pixels).
const solidAlpha = 0x8000

// Solid is img trimmed to its mark: the smallest box holding every pixel
// at least half opaque. An image with no such pixel is answered whole; so is
// one that cannot be cut.
func Solid(img image.Image) image.Image {
	b := img.Bounds()
	box := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a >= solidAlpha {
				box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
				box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
			}
		}
	}
	cut, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok || box.Empty() {
		return img
	}
	return cut.SubImage(box)
}
