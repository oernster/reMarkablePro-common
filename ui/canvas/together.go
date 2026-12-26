package canvas

import (
	"image"
	"runtime"
	"sync"
)

// Together shares n pieces of work out between the processor's cores, calling
// do once for each. It waits for them all. A panic in one is passed on to
// the caller, whose guard can say so, rather than ending the app.
func Together(n int, do func(i int)) {
	workers := min(n, runtime.GOMAXPROCS(0))
	var (
		all    sync.WaitGroup
		once   sync.Once
		failed any
	)
	for w := range workers {
		all.Go(func() {
			defer func() {
				if p := recover(); p != nil {
					once.Do(func() { failed = p })
				}
			}()
			for i := w; i < n; i += workers {
				do(i)
			}
		})
	}
	all.Wait()
	if failed != nil {
		panic(failed)
	}
}

// Strips are box cut across into n of the same height.
func Strips(box image.Rectangle, n int) []image.Rectangle {
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = image.Rect(box.Min.X, box.Min.Y+box.Dy()*i/len(out), box.Max.X, box.Min.Y+box.Dy()*(i+1)/len(out))
	}
	return out
}

// sharedStrips is how many strips Shared cuts: two for each of the tablet's
// four cores, so one full strip holds up less. It is the same on every
// machine, since the soft edge of a shape is rounded a little differently
// where a strip cuts it.
const sharedStrips = 8

// Shared draws on every core at once: draw is called for each strip of box
// with a canvas that keeps only what falls in that strip, so each call draws
// the whole of it, in order. It may draw shapes alone: the fonts are not safe
// to share.
func (c Canvas) Shared(box image.Rectangle, draw func(c Canvas)) {
	strips := Strips(c.v.rect(box).Intersect(c.Img.Bounds()), sharedStrips)
	Together(len(strips), func(i int) {
		part := c
		part.Img = c.Img.SubImage(strips[i]).(*image.RGBA)
		part.fonts = nil
		draw(part)
	})
}
