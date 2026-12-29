package gameloop

import (
	"bytes"
	"encoding/binary"
	"image"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/screens"
)

const (
	pixel = 4 // bytes of one
	// apart is how many rows that are the same part two areas that differ. Closer ones are shown as one.
	apart = 24
)

// changed is where two frames of a size differ: bands across the page, each as wide as what differs in it.
func changed(was, is *image.RGBA) (bands []image.Rectangle) {
	wide := is.Rect.Dx() * pixel
	for y := range is.Rect.Dy() {
		a, b := was.Pix[y*was.Stride:][:wide], is.Pix[y*is.Stride:][:wide]
		if bytes.Equal(a, b) {
			continue
		}
		from, to := 0, wide/pixel
		for differs := false; !differs; from++ {
			differs = !bytes.Equal(a[from*pixel:][:pixel], b[from*pixel:][:pixel])
		}
		for differs := false; !differs; to-- {
			differs = !bytes.Equal(a[(to-1)*pixel:][:pixel], b[(to-1)*pixel:][:pixel])
		}
		row := image.Rect(from-1, y, to+1, y+1)
		if n := len(bands); n > 0 && y-bands[n-1].Max.Y < apart {
			bands[n-1] = bands[n-1].Union(row)
		} else {
			bands = append(bands, row)
		}
	}
	return bands
}

// turn turns a frame by half a circle, for whoever sits at the other side.
func turn(f *image.RGBA) {
	for i, j := 0, len(f.Pix)-pixel; i < j; i, j = i+pixel, j-pixel {
		a, b := binary.NativeEndian.Uint32(f.Pix[i:]), binary.NativeEndian.Uint32(f.Pix[j:])
		binary.NativeEndian.PutUint32(f.Pix[i:], b)
		binary.NativeEndian.PutUint32(f.Pix[j:], a)
	}
}

// opposite is where a place on a page of a size is once the page is turned.
func opposite(p, size image.Point) image.Point { return size.Sub(image.Pt(1, 1)).Sub(p) }

// turned draws the shared screens for whoever sits at the other side.
type turned struct{ of screens.Drawer }

func (t turned) Shared() screens.Geometry {
	g := t.of.Shared()
	other := func(r image.Rectangle) image.Rectangle {
		size := image.Pt(g.Width, g.Height)
		return image.Rectangle{Min: size.Sub(r.Max), Max: size.Sub(r.Min)}
	}
	rows := make([]image.Rectangle, len(g.Menu))
	for i, r := range g.Menu {
		rows[i] = other(r)
	}
	g.Menu = rows
	g.AboutBack, g.StoryBack, g.StoryPrev, g.StoryNext = other(g.AboutBack), other(g.StoryBack), other(g.StoryPrev), other(g.StoryNext)
	return g
}

func (t turned) StoryPages(v story.View) int { return t.of.StoryPages(v) }

func (t turned) Menu(under *image.RGBA) *image.RGBA      { return half(t.of.Menu(under)) }
func (t turned) About(a screens.About) *image.RGBA       { return half(t.of.About(a)) }
func (t turned) Story(v story.View, n int) *image.RGBA   { return half(t.of.Story(v, n)) }
func (t turned) Licence(v story.View, n int) *image.RGBA { return half(t.of.Licence(v, n)) }
func (t turned) Choices(title string, labels []string, marked int) *image.RGBA {
	return half(t.of.Choices(title, labels, marked)) // no choice is offered while a page is turned
}

func half(f *image.RGBA) *image.RGBA {
	turn(f)
	return f
}
