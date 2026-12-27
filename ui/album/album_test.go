package album

import (
	"errors"
	"image"
	"sync/atomic"
	"testing"

	"remarkablepro-common/testkit"
)

// A page's pictures are each read once, whole or cut to fill their room; the
// oldest are let go. One that cannot be read is said in the log and left out.
func TestAPagesPictures(t *testing.T) {
	t.Parallel()
	var reads atomic.Int32
	log := &testkit.Log{}
	a := New(func(key string) (image.Image, error) {
		reads.Add(1)
		switch key {
		case "gone":
			return nil, errors.New("not there")
		case "broken":
			panic("a broken file")
		}
		return image.NewRGBA(image.Rect(0, 0, 40, 20)), nil
	}, 2, log)
	room := image.Pt(10, 10)
	whole, fills := Want[string]{Key: "a", Room: room}, Want[string]{Key: "a", Room: room, Fills: true}
	page := a.All([]Want[string]{whole, whole, fills})
	if page[0].Bounds().Size() != image.Pt(10, 5) || page[1] != page[0] || page[2].Bounds().Size() != room || reads.Load() != 2 {
		t.Errorf("%v and %v from %d reads", page[0].Bounds(), page[2].Bounds(), reads.Load())
	}
	if a.All([]Want[string]{whole})[0] != page[0] || reads.Load() != 2 {
		t.Error("a picture held is read again")
	}
	a.All([]Want[string]{{Key: "b", Room: room}})
	if a.All([]Want[string]{whole}); reads.Load() != 4 {
		t.Errorf("the oldest is still held after %d reads", reads.Load())
	}
	bad := a.All([]Want[string]{{Key: "gone", Room: room}, {Key: "broken", Room: room}, whole})
	if bad[0] != nil || bad[1] != nil || bad[2] == nil || !log.Says("picture of gone: not there") || !log.Says("picture of broken: a fault: a broken file") {
		t.Errorf("a page of faults is %v", bad)
	}
}

// A whole picture is no more than so many times its own size, which the album answers of any it has
// drawn.
func TestAPicturesOwnSize(t *testing.T) {
	t.Parallel()
	a := New(func(string) (image.Image, error) { return image.NewRGBA(image.Rect(0, 0, 40, 20)), nil }, 4, &testkit.Log{})
	if got := a.Size("a"); got != (image.Point{}) {
		t.Errorf("one never drawn is %v", got)
	}
	room := image.Pt(100, 100)
	for most, want := range map[int]image.Point{0: {X: 100, Y: 50}, 1: {X: 40, Y: 20}, 2: {X: 80, Y: 40}, 3: {X: 100, Y: 50}} {
		if got := a.All([]Want[string]{{Key: "a", Room: room, Most: most}})[0].Bounds().Size(); got != want {
			t.Errorf("%d times its size at the most it is %v, not %v", most, got, want)
		}
	}
	if got := a.Size("a"); got != image.Pt(40, 20) {
		t.Errorf("its own size is %v", got)
	}
}
