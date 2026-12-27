package canvas

import (
	"image"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
)

const (
	hues     = 3 // red, green and blue, the numbers held of each point
	rgbaStep = 4 // bytes of a point of image.RGBA
	full     = 0xffff
	widen    = 0x101 // from 8 bits to 16
	narrow   = 8     // bits, back again
	half     = .5
)

// scaled draws the part of src in crop over all of dst, smoothed as xdraw.BiLinear does it, to the
// same pixel. That one works down each column of the picture: on the tablet it took over half of
// the time of a page with photographs. This goes along the rows, on every core.
func scaled(dst *image.RGBA, src image.Image, crop image.Rectangle) {
	row := rowsOf(src, crop)
	if row == nil {
		xdraw.BiLinear.Scale(dst, dst.Rect, src, crop, draw.Over, nil)
		return
	}
	across, down := shares(dst.Rect.Dx(), crop.Dx()), shares(dst.Rect.Dy(), crop.Dy())
	most := 0
	for _, s := range down {
		most = max(most, len(s.weights))
	}
	strips := Strips(image.Rect(0, 0, len(across), len(down)), sharedStrips)
	Together(len(strips), func(i int) {
		lines := newLines(most, across, crop.Dx(), row)
		sums := make([]float64, hues*len(across))
		for y := strips[i].Min.Y; y < strips[i].Max.Y; y++ {
			lines.sum(down[y], sums)
			out := dst.Pix[y*dst.Stride:][:rgbaStep*len(across)]
			for x := range across {
				for h := range hues {
					out[rgbaStep*x+h] = shade(sums[hues*x+h] * down[y].part)
				}
				out[rgbaStep*x+hues] = math.MaxUint8
			}
		}
	})
}

func shade(v float64) uint8 {
	return uint8(max(0, min(full, int32(float64(full*v)+half))) >> narrow)
}

// share is what makes one row or column of the picture drawn: those of the source from first on,
// each with its weight. part is 1 over all the weights.
type share struct {
	first   int
	weights []float64
	part    float64
}

// shares are those of each of so many rows or columns, made of so many of the source.
func shares(of, from int) []share {
	step := float64(from) / float64(of)
	reach := max(1, step)
	out := make([]share, of)
	for i := range out {
		mid := float64((float64(i)+half)*step) - half
		s, all := &out[i], 0.0
		for at := max(0, int(math.Floor(mid-reach))); at < min(from, int(math.Ceil(mid+reach))); at++ {
			weight := 1 - math.Abs((mid-float64(at))*(1/reach))
			if weight <= 0 {
				continue
			}
			if len(s.weights) == 0 {
				s.first = at
			}
			s.weights = append(s.weights, weight)
			all += weight
		}
		s.part = 1 / all
	}
	return out
}

// lines are the last rows of the source, already at the width drawn.
type lines struct {
	across []share
	row    func(y int, out []float64)
	whole  []float64 // one row at the source's own width
	held   [][]float64
	of     []int // which row each of them is
}

func newLines(most int, across []share, wide int, row func(int, []float64)) *lines {
	l := &lines{across: across, row: row, whole: make([]float64, hues*wide), held: make([][]float64, most), of: make([]int, most)}
	for i := range l.held {
		l.held[i], l.of[i] = make([]float64, hues*len(across)), -1
	}
	return l
}

func (l *lines) at(y int) []float64 {
	slot := y % len(l.held)
	out := l.held[slot]
	if l.of[slot] == y {
		return out
	}
	l.of[slot] = y
	l.row(y, l.whole)
	for x, s := range l.across {
		var red, green, blue float64
		from := l.whole[hues*s.first:][:hues*len(s.weights)]
		for i, w := range s.weights {
			red += float64(from[hues*i] * w)
			green += float64(from[hues*i+1] * w)
			blue += float64(from[hues*i+2] * w)
		}
		part := s.part / full
		out[hues*x], out[hues*x+1], out[hues*x+2] = red*part, green*part, blue*part
	}
	return out
}

// sum adds up the rows of a share, each by its weight.
func (l *lines) sum(of share, sums []float64) {
	clear(sums)
	for i, w := range of.weights {
		for x, v := range l.at(of.first + i) {
			sums[x] += float64(v * w)
		}
	}
}

// rowsOf reads a row of a part of a picture, its points as numbers up to full; nil for a kind of
// picture it does not know or one that can be seen through.
func rowsOf(src image.Image, crop image.Rectangle) func(y int, out []float64) {
	if !crop.In(src.Bounds()) {
		return nil
	}
	switch src := src.(type) {
	case *image.RGBA:
		if !src.Opaque() {
			return nil
		}
		return func(y int, out []float64) {
			pix := src.Pix[src.PixOffset(crop.Min.X, crop.Min.Y+y):]
			for x := range crop.Dx() {
				for h := range hues {
					out[hues*x+h] = float64(uint32(pix[rgbaStep*x+h]) * widen)
				}
			}
		}
	case *image.YCbCr:
		return func(y int, out []float64) {
			for x := range crop.Dx() {
				red, green, blue, _ := src.YCbCrAt(crop.Min.X+x, crop.Min.Y+y).RGBA()
				out[hues*x], out[hues*x+1], out[hues*x+2] = float64(red), float64(green), float64(blue)
			}
		}
	}
	return nil
}
