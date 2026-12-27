// Package plot draws many-sided shapes into part of a frame quickly: filled
// with one colour each, then outlined. The shared canvas works out each
// shape's soft edge over the whole of the box round it, which took up to
// 3.8 seconds a map on the tablet. Here a shape is filled to whole
// pixels, since its outline covers the edge; only the outline is soft.
package plot

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"

	"remarkablepro-common/ui/canvas"
)

// Dot is a point in the frame's pixels.
type Dot struct{ X, Y float32 }

// Near reports whether o lies less than d from p, counted along both sides.
func (p Dot) Near(o Dot, d float32) bool { return abs(p.X-o.X)+abs(p.Y-o.Y) < d }

func abs(v float32) float32 { return max(v, -v) }

// Line is a closed line through its dots.
type Line []Dot

// Box is the whole pixels round a line.
func (l Line) Box() (r image.Rectangle) {
	for i, d := range l {
		at := image.Rect(int(d.X), int(d.Y), int(d.X)+1, int(d.Y)+1)
		if i == 0 {
			r = at
		}
		r = r.Union(at)
	}
	return r
}

// Shape is land: outlines and holes in any order.
type Shape []Line

// Run is a stretch of one row inside a shape.
type Run struct{ From, To, Y int }

// Width is how many pixels long it is.
func (r Run) Width() int { return r.To - r.From }

// Band is a strip of rows of a frame, the whole of its box when it is not
// shared out. Strips of one frame can be drawn into at once.
type Band struct {
	img *image.RGBA
	box image.Rectangle
	// ink is how much of each pixel the outlines drawn since the last Paint
	// cover; rows are the crossings of each row of the shape being filled.
	ink  []uint8
	rows [][]float32
}

// NewBand draws into the part of img within box.
func NewBand(img *image.RGBA, box image.Rectangle) *Band {
	box = box.Intersect(img.Rect)
	return &Band{img: img, box: box, ink: make([]uint8, box.Dx()*box.Dy()), rows: make([][]float32, box.Dy())}
}

// Bands are strips of box for canvas.Together to draw into, one a core.
func Bands(img *image.RGBA, box image.Rectangle) []*Band {
	strips := canvas.Strips(box, runtime.GOMAXPROCS(0))
	out := make([]*Band, len(strips))
	for i, s := range strips {
		out[i] = NewBand(img, s)
	}
	return out
}

// half is the middle of a pixel.
const half = 0.5

// Fill paints the pixels whose middles lie inside s, over what was inked there,
// and answers the longest run of them within room.
func (b *Band) Fill(s Shape, col color.RGBA, room image.Rectangle) (longest Run) {
	top, bottom := b.box.Max.Y, b.box.Min.Y
	for _, l := range s {
		last := l[len(l)-1]
		for _, d := range l {
			p, q := last, d
			last = d
			if p.Y > q.Y {
				p, q = q, p
			}
			// The rows whose middles lie from p's height up to q's.
			from, to := max(row(p.Y), b.box.Min.Y), min(row(q.Y), b.box.Max.Y)
			if from >= to {
				continue
			}
			top, bottom = min(top, from), max(bottom, to)
			slope := (q.X - p.X) / (q.Y - p.Y)
			for y := from; y < to; y++ {
				i := y - b.box.Min.Y
				b.rows[i] = append(b.rows[i], p.X+(float32(y)+half-p.Y)*slope)
			}
		}
	}
	for y := top; y < bottom; y++ {
		xs := b.rows[y-b.box.Min.Y]
		slices.Sort(xs)
		for i := 1; i < len(xs); i += 2 {
			from, to := max(row(xs[i-1]), b.box.Min.X), min(row(xs[i]), b.box.Max.X)
			if from >= to {
				continue
			}
			b.run(from, to, y, col)
			if y < room.Min.Y || y >= room.Max.Y {
				continue
			}
			if r := (Run{max(from, room.Min.X), min(to, room.Max.X), y}); r.Width() > longest.Width() {
				longest = r
			}
		}
		b.rows[y-b.box.Min.Y] = xs[:0]
	}
	return longest
}

// row is the first pixel whose middle is at v or past it.
func row(v float32) int { return int(math.Ceil(float64(v) - half)) }

func (b *Band) run(from, to, y int, col color.RGBA) {
	ink := (y - b.box.Min.Y) * b.box.Dx()
	clear(b.ink[ink+from-b.box.Min.X : ink+to-b.box.Min.X])
	pix := b.img.Pix[b.img.PixOffset(from, y):b.img.PixOffset(to, y)]
	for i := 0; i < len(pix); i += 4 {
		p := pix[i : i+4 : i+4]
		p[0], p[1], p[2], p[3] = col.R, col.G, col.B, col.A
	}
}

const solid = math.MaxUint8

// Outline inks the lines of s, width pixels wide with round joints, for the
// next Paint.
func (b *Band) Outline(s Shape, width float32) {
	for _, l := range s {
		last := l[len(l)-1]
		for _, d := range l {
			b.stroke(last, d, width/2)
			last = d
		}
	}
}

// stroke inks every pixel by how much of it lies within r of the line from p
// to q: wholly up to half a pixel inside its edge, not at all from half a
// pixel outside it.
func (b *Band) stroke(p, q Dot, r float32) {
	if p.Y > q.Y {
		p, q = q, p
	}
	reach := r + half
	from, to := max(row(p.Y-reach), b.box.Min.Y), min(row(q.Y+reach), b.box.Max.Y)
	if from >= to || max(p.X, q.X)+reach < float32(b.box.Min.X) || min(p.X, q.X)-reach > float32(b.box.Max.X) {
		return
	}
	dx, dy := q.X-p.X, q.Y-p.Y
	long := dx*dx + dy*dy
	inner, outer := (r-half)*(r-half), reach*reach
	for y := from; y < to; y++ {
		my := float32(y) + half
		// The part of the line that can reach this row.
		x0, x1 := p.X, q.X
		if dy > 0 {
			x0 = p.X + dx*max(0, min((my-reach-p.Y)/dy, 1))
			x1 = p.X + dx*max(0, min((my+reach-p.Y)/dy, 1))
		}
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		start, end := max(row(x0-reach), b.box.Min.X), min(row(x1+reach), b.box.Max.X)
		if start >= end {
			continue
		}
		ink := b.ink[(y-b.box.Min.Y)*b.box.Dx():]
		for x := start; x < end; x++ {
			mx := float32(x) + half
			along := float32(0)
			if long > 0 {
				along = max(0, min(((mx-p.X)*dx+(my-p.Y)*dy)/long, 1))
			}
			ex, ey := mx-p.X-along*dx, my-p.Y-along*dy
			away := ex*ex + ey*ey
			if away >= outer {
				continue
			}
			cover := uint8(solid)
			if away > inner {
				cover = uint8((reach - float32(math.Sqrt(float64(away)))) * solid)
			}
			if at := &ink[x-b.box.Min.X]; cover > *at {
				*at = cover
			}
		}
	}
}

// Paint puts the outlines inked since the last one on the frame in col.
func (b *Band) Paint(col color.RGBA) {
	w := b.box.Dx()
	for y := range b.box.Dy() {
		ink := b.ink[y*w : (y+1)*w]
		pix := b.img.Pix[b.img.PixOffset(b.box.Min.X, b.box.Min.Y+y):]
		for x, c := range ink {
			if c == 0 {
				continue
			}
			ink[x] = 0
			p := pix[x*4 : x*4+4 : x*4+4]
			p[0], p[1], p[2] = mix(p[0], col.R, c), mix(p[1], col.G, c), mix(p[2], col.B, c)
		}
	}
}

func mix(under, over, cover uint8) uint8 {
	return uint8((int(under)*(solid-int(cover)) + int(over)*int(cover)) / solid)
}
