// Package album holds an app's built-in pictures at the sizes they are drawn,
// each scaled once.
package album

import (
	"fmt"
	"image"
	"slices"
	"sync"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/canvas"
)

// Want is a picture by its key and the room it has. Fills cuts it to the
// room's shape; else it is whole and as large as the room lets it be. Most is how many times its own
// size a whole one may be drawn, 0 for no limit.
type Want[K comparable] struct {
	Key   K
	Room  image.Point
	Fills bool
	Most  int
}

// Album is the pictures drawn last.
type Album[K comparable] struct {
	read  func(key K) (image.Image, error)
	most  int
	log   logging.Logger
	held  map[Want[K]]image.Image
	order []Want[K] // the oldest first
	sizes map[K]image.Point
}

// New is an album of the pictures read answers by a key, holding at most so
// many ready.
func New[K comparable](read func(key K) (image.Image, error), most int, log logging.Logger) *Album[K] {
	return &Album[K]{read: read, most: most, log: log, held: map[Want[K]]image.Image{}, sizes: map[K]image.Point{}}
}

// Size is that of a picture itself, however it was drawn; none for one never drawn.
func (a *Album[K]) Size(key K) image.Point { return a.sizes[key] }

// All are the pictures of a page; nil, with a line in the log, for one that cannot be read. Those not held are
// made side by side: one after another, a page of eight took over a second
// on the tablet.
func (a *Album[K]) All(page []Want[K]) []image.Image {
	var missing []Want[K]
	for _, w := range page {
		if _, ok := a.held[w]; !ok && !slices.Contains(missing, w) {
			missing = append(missing, w)
		}
	}
	made, own, faults := make([]image.Image, len(missing)), make([]image.Point, len(missing)), make([]error, len(missing))
	var wait sync.WaitGroup
	for i, w := range missing {
		wait.Go(func() { made[i], own[i], faults[i] = a.fit(w) })
	}
	wait.Wait()
	fresh := map[Want[K]]image.Image{}
	for i, w := range missing {
		if faults[i] != nil {
			a.log.Printf("picture of %v: %v", w.Key, faults[i])
			continue
		}
		fresh[w] = made[i]
	}
	out := make([]image.Image, len(page))
	for i, w := range page {
		if out[i] = a.held[w]; out[i] == nil {
			out[i] = fresh[w]
		}
	}
	for i, w := range missing {
		if faults[i] == nil {
			a.hold(w, made[i])
			a.sizes[w.Key] = own[i]
		}
	}
	return out
}

// fit reads a picture and scales it; own is the size it had. A panic is a picture that cannot be read:
// left alone on its own goroutine it would end the app.
func (a *Album[K]) fit(w Want[K]) (img image.Image, own image.Point, err error) {
	defer func() {
		if r := recover(); r != nil {
			img, own, err = nil, image.Point{}, fmt.Errorf("a fault: %v", r)
		}
	}()
	whole, err := a.read(w.Key)
	if err != nil {
		return nil, own, err
	}
	own = whole.Bounds().Size()
	if w.Fills {
		return canvas.Fit(whole, w.Room), own, nil
	}
	room := w.Room
	if w.Most > 0 {
		room.X, room.Y = min(room.X, w.Most*own.X), min(room.Y, w.Most*own.Y)
	}
	return canvas.Whole(whole, room), own, nil
}

func (a *Album[K]) hold(w Want[K], img image.Image) {
	if len(a.order) == a.most {
		delete(a.held, a.order[0])
		a.order = a.order[1:]
	}
	a.held[w], a.order = img, append(a.order, w)
}
