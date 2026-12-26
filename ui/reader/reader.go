// Package reader shows kept articles a page at a time, their pictures read
// beside an app's run loop: Loader reads the pictures, Article is the one
// showing, laid out for the way the tablet is held.
package reader

import (
	"context"
	"fmt"
	"image"
	"sync"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Want names a picture as a screen shows it: cut and scaled to Size, else
// whole when Size is empty.
type Want struct {
	Link string
	Size image.Point
}

// Whole is p as an article shows it.
func Whole(p article.Picture) Want { return Want{Link: p.Link} }

// Batch is pictures read together; nil marks one that could not be had. Fault
// is a panic one stopped on.
type Batch struct {
	run   int
	Pics  map[Want]image.Image
	Fault string
}

// Loader holds the pictures at hand and reads others beside the run loop.
// Only the loop's goroutine calls it.
type Loader struct {
	read  func(ctx context.Context, w Want) (image.Image, error)
	awake func() (release func())
	log   logging.Logger

	pics map[Want]image.Image
	// asked are the ones being read by the load under way, whose answers
	// carry its run.
	asked map[Want]bool
	// loaded has room for every batch of that load, so the reading never waits
	// for a loop that is busy with another screen.
	loaded chan Batch
	run    int
	stop   context.CancelFunc
}

// NewLoader reads pictures with read, keeping the tablet awake meanwhile.
func NewLoader(read func(ctx context.Context, w Want) (image.Image, error), awake func() (release func()), log logging.Logger) *Loader {
	return &Loader{read: read, awake: awake, log: log, pics: map[Want]image.Image{}}
}

// At is the picture w names if it is at hand; tried reports whether it has
// been read, so nil then means it could not be had.
func (l *Loader) At(w Want) (img image.Image, tried bool) {
	img, tried = l.pics[w]
	return img, tried
}

// Loaded answers each batch of the load under way; hand it to Took. Ask for it
// anew each time round the loop.
func (l *Loader) Loaded() <-chan Batch { return l.loaded }

// Load has the pictures of groups read, a group at a time, dropping those no
// longer shown but the ones in held; one of those that could not be had goes
// too, so it is tried again on the way back. When every one missing is being
// read already, that goes on.
func (l *Loader) Load(ctx context.Context, held map[Want]bool, groups ...[]Want) {
	shown := map[Want]bool{}
	var todo [][]Want
	underWay := true
	for _, g := range groups {
		var missing []Want
		for _, w := range g {
			_, tried := l.pics[w]
			if !tried && !shown[w] {
				missing = append(missing, w)
				underWay = underWay && l.asked[w]
			}
			shown[w] = true
		}
		if len(missing) > 0 {
			todo = append(todo, missing)
		}
	}
	for w, img := range l.pics {
		if !shown[w] && (!held[w] || img == nil) {
			delete(l.pics, w)
		}
	}
	if underWay && len(todo) > 0 {
		return
	}
	if l.stop != nil {
		l.stop()
	}
	l.run++
	l.asked = map[Want]bool{}
	for _, g := range todo {
		for _, w := range g {
			l.asked[w] = true
		}
	}
	ctx, l.stop = context.WithCancel(ctx)
	if len(todo) > 0 {
		l.loaded = make(chan Batch, len(todo))
		go l.readAll(ctx, l.run, todo, l.loaded, l.awake())
	}
}

// readAll reads each group's pictures at once and answers a group at a time,
// then lets the tablet sleep.
func (l *Loader) readAll(ctx context.Context, run int, groups [][]Want, to chan<- Batch, release func()) {
	defer release()
	for _, g := range groups {
		got := make([]image.Image, len(g))
		faults := make([]string, len(g))
		var wg sync.WaitGroup
		for i, w := range g {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					if p := recover(); p != nil {
						faults[i] = fmt.Sprint(p)
					}
				}()
				img, err := l.read(ctx, w)
				if err == nil {
					got[i] = img
				} else if ctx.Err() == nil {
					l.log.Printf("picture %s: %v", w.Link, err)
				}
			}()
		}
		wg.Wait()
		b := Batch{run: run, Pics: map[Want]image.Image{}}
		for i, w := range g {
			b.Pics[w] = got[i]
			b.Fault += faults[i]
		}
		if ctx.Err() != nil {
			return
		}
		to <- b
	}
}

// Took keeps a batch's pictures; false for one of a load since given up.
func (l *Loader) Took(b Batch) bool {
	if b.run != l.run {
		return false
	}
	for w, img := range b.Pics {
		l.pics[w] = img
		delete(l.asked, w)
	}
	return true
}

// Article is the article showing, laid out for one layout; none when Title is
// empty.
type Article struct {
	Title   string
	Reading reading.Reading
	Laid    screens.StoryLayout
	laidFor surface.Layout
}

// Turn readies page, held inside the article, for drawing in layout: it
// answers the page and has its pictures and those of the page after it read. A
// picture that could not be had goes, its caption with it, giving its space
// to the words.
func (a *Article) Turn(ctx context.Context, l *Loader, held map[Want]bool, layout surface.Layout,
	lay func(story.View) screens.StoryLayout, page int) int {
	body := a.Reading.View.Body
	for i, pic := range a.Reading.Pictures {
		if img, tried := l.At(Whole(pic)); tried && img == nil {
			body[i] = story.Block{}
			delete(a.Reading.Pictures, i)
			a.Laid = screens.StoryLayout{}
		}
	}
	if a.Laid.Pages() == 0 || a.laidFor != layout {
		a.Laid, a.laidFor = lay(a.Reading.View), layout
	}
	page = max(0, min(page, a.Laid.Pages()-1))
	var groups [2][]Want
	for i, pic := range a.Reading.Pictures {
		body[i].Picture = nil
		for ahead := range groups {
			if a.Laid.Holds(page+ahead, i) {
				w := Whole(pic)
				groups[ahead] = append(groups[ahead], w)
				if img, _ := l.At(w); img != nil {
					body[i].Picture = img
				}
			}
		}
	}
	l.Load(ctx, held, groups[:]...)
	return page
}

// Shows reports whether page shows one of b's pictures.
func (a *Article) Shows(b Batch, page int) bool {
	for i, pic := range a.Reading.Pictures {
		if _, ok := b.Pics[Whole(pic)]; ok && a.Laid.Holds(page, i) {
			return true
		}
	}
	return false
}
