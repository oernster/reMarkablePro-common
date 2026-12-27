package atlas

import (
	"image"
	"math"

	"remarkablepro-common/ui/canvas"
)

// Crowd is a drawing whose words must find their places: Room is where they may stand, Taken what
// none may touch, Lines what they keep off as far as they can. Points are the things that are
// told of: words stand nearer to their own than to another.
type Crowd struct {
	Room   image.Rectangle
	Taken  []image.Rectangle
	Lines  [][][2]float64
	Points [][2]float64
}

// Beside is a place for words from the thing they are of.
type Beside struct {
	X, Y   int
	Anchor canvas.Anchor
}

// How far words reach over their line and under it, of their size.
const (
	reachUp   = .8
	reachDown = .22
)

// Beside draws words of a thing in the first of some places that is clear, else in the nearest one
// round the thing that is, else where they lie on the least of the lines. The place is taken then.
func (s *Sheet) Beside(c *Crowd, words string, at [2]float64, px int, st canvas.Style, first ...Beside) {
	const astray = 1000 // is worse than any lines
	w, up, down := s.WidthOf(words, px, st), int(reachUp*float64(px)), int(reachDown*float64(px))
	var best image.Rectangle
	least := math.MaxInt
	try := func(b image.Rectangle) bool {
		if !b.In(c.Room) || c.touches(b) {
			return false
		}
		n := c.covers(b)
		if c.astray(b, at) {
			n += astray
		}
		if n < least {
			best, least = b, n
		}
		return n == 0
	}
	func() {
		for _, p := range first {
			x, y := int(at[0])+p.X, int(at[1])+p.Y
			switch p.Anchor {
			case canvas.Middle:
				x -= w / 2
			case canvas.End:
				x -= w
			}
			if try(image.Rect(x, y-up, x+w, y+down)) {
				return
			}
		}
		const from, to, by, ways = 24, 420, 22, 16
		for far := from; far < to; far += by {
			for i := range ways {
				sin, cos := math.Sincos(2 * math.Pi * float64(i) / ways)
				x, y := at[0]+cos*float64(far+w/2)-float64(w)/2, at[1]+sin*float64(far+(up+down)/2)-float64(up+down)/2
				if try(image.Rect(int(x), int(y), int(x)+w, int(y)+up+down)) {
					return
				}
			}
		}
	}()
	if best.Empty() {
		s.Cut = append(s.Cut, words)
		return
	}
	c.Taken = append(c.Taken, best)
	s.Haloed(words, image.Pt(best.Min.X, best.Max.Y-down), px, st, canvas.Start)
}

// touches says that something else is in a place.
func (c *Crowd) touches(r image.Rectangle) bool {
	for _, t := range c.Taken {
		if r.Overlaps(t) {
			return true
		}
	}
	return false
}

// covers is how many pieces of the lines go through a place, with half the width of a line.
func (c *Crowd) covers(r image.Rectangle) (n int) {
	const half = 5
	r = r.Inset(-half)
	for _, line := range c.Lines {
		for i := 1; i < len(line); i++ {
			if crosses(line[i-1], line[i], r) {
				n++
			}
		}
	}
	return n
}

// crosses says that a line from a to b goes through r: what is left of it between each pair of
// r's sides is not nothing.
func crosses(a, b [2]float64, r image.Rectangle) bool {
	from, to := 0.0, 1.0
	for i, side := range [2][2]float64{{float64(r.Min.X), float64(r.Max.X)}, {float64(r.Min.Y), float64(r.Max.Y)}} {
		long := b[i] - a[i]
		if long == 0 {
			if a[i] < side[0] || a[i] > side[1] {
				return false
			}
			continue
		}
		in, out := (side[0]-a[i])/long, (side[1]-a[i])/long
		from, to = max(from, min(in, out)), min(to, max(in, out))
	}
	return from <= to
}

// astray says that a place is nearer to another thing than to the one at own.
func (c *Crowd) astray(r image.Rectangle, own [2]float64) bool {
	far := func(at [2]float64) float64 {
		x, y := min(max(at[0], float64(r.Min.X)), float64(r.Max.X)), min(max(at[1], float64(r.Min.Y)), float64(r.Max.Y))
		return math.Hypot(at[0]-x, at[1]-y)
	}
	for _, p := range c.Points {
		if p != own && far(p) < far(own) {
			return true
		}
	}
	return false
}
