package writing

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/theme"
)

// Handwriting is drawn in whole pixels of one colour: smoothed edges are mixed shades,
// which the panel shows as grey.

// shade is how much of its colour a shader lays down at each pass.
const shade = 0.22

// Ink draws the part of a stroke that is on img, to placing its points.
func Ink(img *image.RGBA, st ink.Stroke, to func(ink.Point) ink.Point) {
	col := theme.Ink(st.Hue)
	clip := img.Bounds()
	switch st.Pen {
	case ink.Shader:
		m := &mask{img: img, box: clip, on: make([]bool, clip.Dx()*clip.Dy())}
		trace(st.Points, to, clip, m.span)
		m.lay(col)
	case ink.Pencil, ink.Mechanical:
		trace(st.Points, to, clip, func(y, x0, x1 int) { grained(img, col, y, x0, x1) })
	default:
		trace(st.Points, to, clip, func(y, x0, x1 int) { solid(img, col, y, x0, x1) })
	}
}

func put(p []uint8, c color.RGBA) { p[0], p[1], p[2], p[3] = c.R, c.G, c.B, c.A }

const pixel = 4 // the bytes of one

func solid(img *image.RGBA, c color.RGBA, y, x0, x1 int) {
	row := img.Pix[img.PixOffset(x0, y):][:(x1-x0)*pixel]
	for i := 0; i < len(row); i += pixel {
		put(row[i:i+pixel], c)
	}
}

// grained leaves out the pixels the paper's grain keeps from a pencil. The
// grain is the screen's, so a part drawn again matches what is beside it.
func grained(img *image.RGBA, c color.RGBA, y, x0, x1 int) {
	const (
		mixX, mixY, mix = 0x9e3779b1, 0x85ebca77, 0xc2b2ae3d
		shift, of       = 15, 100
		bare            = 28 // of a hundred
	)
	for x := x0; x < x1; x++ {
		h := uint32(x)*mixX ^ uint32(y)*mixY
		h = (h ^ h>>shift) * mix
		if (h^h>>shift)%of >= bare {
			put(img.Pix[img.PixOffset(x, y):], c)
		}
	}
}

// mask gathers the pixels of a stroke, so that crossing itself lays nothing
// down twice.
type mask struct {
	img *image.RGBA
	box image.Rectangle
	on  []bool
}

func (m *mask) span(y, x0, x1 int) {
	from := (y-m.box.Min.Y)*m.box.Dx() - m.box.Min.X
	for x := x0; x < x1; x++ {
		m.on[from+x] = true
	}
}

// lay mixes c into the pixels gathered.
func (m *mask) lay(c color.RGBA) {
	mixed := func(under, over uint8) uint8 {
		return uint8(math.Round(float64(under)*(1-shade) + float64(over)*shade))
	}
	for i, on := range m.on {
		if on {
			p := m.img.Pix[m.img.PixOffset(m.box.Min.X+i%m.box.Dx(), m.box.Min.Y+i/m.box.Dx()):]
			p[0], p[1], p[2] = mixed(p[0], c.R), mixed(p[1], c.G), mixed(p[2], c.B)
		}
	}
}

// trace visits the rows of pixels in clip that a line through points covers,
// some of them more than once.
func trace(points []ink.Point, to func(ink.Point) ink.Point, clip image.Rectangle, span func(y, x0, x1 int)) {
	last := to(points[0])
	if len(points) == 1 {
		capsule(last, last, clip, span)
	}
	for _, p := range points[1:] {
		next := to(p)
		capsule(last, next, clip, span)
		last = next
	}
}

// leastInk is the thinnest a line is drawn, in pixels.
const leastInk = 1.5

// capsule visits the rows of the shape two discs and the band between them
// make. It bulges nowhere, so each row is one run of pixels.
func capsule(a, b ink.Point, clip image.Rectangle, span func(y, x0, x1 int)) {
	ra, rb := max(a.W, leastInk)/2, max(b.W, leastInk)/2
	first := max(whole(min(a.Y-ra, b.Y-rb)), clip.Min.Y)
	end := min(whole(max(a.Y+ra, b.Y+rb)), clip.Max.Y)
	if first >= end || max(a.X+ra, b.X+rb) < float64(clip.Min.X) || min(a.X-ra, b.X-rb) > float64(clip.Max.X) {
		return
	}
	var band [4]ink.Point
	if long := math.Hypot(b.X-a.X, b.Y-a.Y); long > 0 {
		nx, ny := (a.Y-b.Y)/long, (b.X-a.X)/long
		band = [4]ink.Point{
			{X: a.X + nx*ra, Y: a.Y + ny*ra}, {X: b.X + nx*rb, Y: b.Y + ny*rb},
			{X: b.X - nx*rb, Y: b.Y - ny*rb}, {X: a.X - nx*ra, Y: a.Y - ny*ra},
		}
	} else {
		band = [4]ink.Point{a, a, a, a}
	}
	for y := first; y < end; y++ {
		at := float64(y) + centre
		lo, hi := math.Inf(1), math.Inf(-1)
		reach := func(x0, x1 float64) { lo, hi = min(lo, x0), max(hi, x1) }
		disc := func(p ink.Point, r float64) {
			if d := at - p.Y; math.Abs(d) <= r {
				half := math.Sqrt(r*r - d*d)
				reach(p.X-half, p.X+half)
			}
		}
		disc(a, ra)
		disc(b, rb)
		for i, p := range band {
			q := band[(i+1)%len(band)]
			if (p.Y <= at) != (q.Y <= at) {
				x := p.X + (at-p.Y)/(q.Y-p.Y)*(q.X-p.X)
				reach(x, x)
			}
		}
		if lo > hi {
			continue
		}
		if x0, x1 := max(whole(lo), clip.Min.X), min(whole(hi), clip.Max.X); x0 < x1 {
			span(y, x0, x1)
		}
	}
}

// centre is the middle of a pixel; whole is the first pixel with its middle at
// v or past it.
const centre = 0.5

func whole(v float64) int { return int(math.Ceil(v - centre)) }
