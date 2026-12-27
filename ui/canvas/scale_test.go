package canvas

import (
	"bytes"
	"image"
	"image/draw"
	"math/rand/v2"
	"testing"

	xdraw "golang.org/x/image/draw"
)

// noise is a picture of points by chance, the same at every run.
func noise(pix ...[]byte) {
	by := rand.New(rand.NewPCG(1, 2))
	for _, p := range pix {
		for i := range p {
			p[i] = byte(by.Uint32())
		}
	}
}

func pictures(size image.Point) map[string]image.Image {
	at := image.Rectangle{Max: size}.Add(image.Pt(3, 5)) // a picture need not begin at 0
	solid, seen, grey := image.NewRGBA(at), image.NewRGBA(at), image.NewGray(at)
	noise(solid.Pix, grey.Pix)
	for i := rgbaStep - 1; i < len(solid.Pix); i += rgbaStep {
		solid.Pix[i] = 0xff
	}
	draw.Draw(seen, image.Rectangle{Min: at.Min, Max: at.Min.Add(size.Div(2))}, solid, at.Min, draw.Src)
	out := map[string]image.Image{"solid": solid, "seen through": seen, "grey": grey}
	for _, ratio := range []image.YCbCrSubsampleRatio{image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio420, image.YCbCrSubsampleRatio422, image.YCbCrSubsampleRatio440} {
		photo := image.NewYCbCr(at, ratio)
		noise(photo.Y, photo.Cb, photo.Cr)
		out[ratio.String()] = photo
	}
	return out
}

// Each kind of picture, made smaller, larger and out of shape, whole and in part, comes out as the
// library's own scaler draws it, to the pixel.
func TestScaledIsAsTheLibraryDrawsIt(t *testing.T) {
	t.Parallel()
	for name, src := range pictures(image.Pt(97, 61)) {
		b := src.Bounds()
		for _, crop := range []image.Rectangle{b, image.Rect(b.Min.X+7, b.Min.Y+3, b.Max.X-20, b.Max.Y-9), image.Rect(b.Min.X, b.Min.Y, b.Min.X+1, b.Min.Y+1)} {
			for _, size := range []image.Point{{40, 25}, {200, 130}, {97, 61}, {13, 300}, {1, 1}, {33, 2}} {
				got, want := image.NewRGBA(image.Rectangle{Max: size}), image.NewRGBA(image.Rectangle{Max: size})
				for _, paper := range []*image.RGBA{got, want} {
					draw.Draw(paper, paper.Rect, image.White, image.Point{}, draw.Src)
				}
				scaled(got, src, crop)
				xdraw.BiLinear.Scale(want, want.Rect, src, crop, draw.Over, nil)
				if !bytes.Equal(got.Pix, want.Pix) {
					t.Errorf("%s, %v of it at %v: not as the library draws it", name, crop, size)
				}
			}
		}
	}
}

func BenchmarkFit(b *testing.B) {
	for name, src := range pictures(image.Pt(1280, 960)) {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				Fit(src, image.Pt(700, 525))
			}
		})
	}
}
