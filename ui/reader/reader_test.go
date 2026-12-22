package reader

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

// patience is far longer than any answer here takes.
const patience = 10 * time.Second

type rig struct {
	*Loader
	mu           sync.Mutex
	reads, lines []string
	awake        int
}

func (r *rig) Printf(format string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, fmt.Sprintf(format, args...))
}

// newRig reads "bad" as a failure, "boom" as a panic and "slow" only when
// stopped.
func newRig() *rig {
	r := &rig{}
	r.Loader = NewLoader(func(ctx context.Context, w Want) (image.Image, error) {
		r.mu.Lock()
		r.reads = append(r.reads, w.Link)
		r.mu.Unlock()
		switch w.Link {
		case "bad":
			return nil, errors.New("no picture")
		case "boom":
			panic("picture bug")
		case "slow":
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return image.NewRGBA(image.Rect(0, 0, 4, 3)), nil
	}, func() func() {
		r.count(1)
		return func() { r.count(-1) }
	}, r)
	return r
}

func (r *rig) count(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.awake += n
}

func (r *rig) next(t *testing.T) Batch {
	t.Helper()
	select {
	case b := <-r.Loaded():
		return b
	case <-time.After(patience):
		t.Fatal("no batch came")
		return Batch{}
	}
}

func TestPicturesAreReadAGroupAtATime(t *testing.T) {
	t.Parallel()
	r := newRig()
	a, bad := Want{Link: "a"}, Want{Link: "bad"}
	r.Load(t.Context(), nil, []Want{a, a}, []Want{bad})
	r.Load(t.Context(), nil, []Want{a}, []Want{bad}) // under way already
	if b := r.next(t); !r.Took(b) || len(b.Pics) != 1 {
		t.Errorf("first batch %+v", b)
	}
	if img, tried := r.At(a); img == nil || !tried {
		t.Error("the first picture is not at hand")
	}
	r.Took(r.next(t))
	if img, tried := r.At(bad); img != nil || !tried {
		t.Error("the one that failed is not marked so")
	}
	r.mu.Lock()
	if len(r.reads) != 2 || len(r.lines) != 1 || !strings.Contains(r.lines[0], "bad") {
		t.Errorf("read %q, log %q", r.reads, r.lines)
	}
	r.mu.Unlock()
	// A held picture stays; a failed one goes even so, to be tried again.
	r.Load(t.Context(), map[Want]bool{a: true, bad: true})
	if _, tried := r.At(a); !tried {
		t.Error("a held picture was dropped")
	}
	if _, tried := r.At(bad); tried {
		t.Error("a failed picture was kept")
	}
	r.Load(t.Context(), nil)
	if _, tried := r.At(a); tried {
		t.Error("a picture no longer shown was kept")
	}
}

// A load given up is stopped, lets the tablet sleep and is not taken; a
// panic comes back as words.
func TestALoadGivenUpIsNotTaken(t *testing.T) {
	t.Parallel()
	r := newRig()
	r.Load(t.Context(), nil, []Want{{Link: "slow"}})
	r.Load(t.Context(), nil, []Want{{Link: "boom"}})
	for {
		b := r.next(t)
		if _, slow := b.Pics[Want{Link: "slow"}]; slow {
			if r.Took(b) {
				t.Error("a batch given up was taken")
			}
			continue
		}
		if !r.Took(b) || !strings.Contains(b.Fault, "picture bug") {
			t.Errorf("batch %+v", b)
		}
		break
	}
	for deadline := time.Now().Add(patience); ; time.Sleep(time.Millisecond) {
		r.mu.Lock()
		awake := r.awake
		r.mu.Unlock()
		if awake == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d loads keep the tablet awake", awake)
		}
	}
}

// Turning to a page has its pictures read; one that could not be had gives
// its space to the words.
func TestAnArticleTurnsItsPages(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	painters := map[surface.Layout]*screens.Painter{}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		painters[l] = screens.NewPainter(screens.For(l, 1), fonts)
	}
	src := article.Article{Name: "Vega", Parts: []article.Part{
		{Picture: article.Picture{Name: "a.jpg", Link: "a", Licence: "CC0", Width: 40, Height: 30}},
		{Picture: article.Picture{Name: "bad.jpg", Link: "bad", Licence: "CC0", Width: 40, Height: 30}}}}
	for range 80 {
		src.Parts = append(src.Parts, article.Part{Text: strings.Repeat("words of it ", 20)})
	}
	r := newRig()
	a := Article{Title: "Vega", Reading: reading.Word(src, func(rune) bool { return true })}
	turn := func(l surface.Layout, page int) int {
		return a.Turn(t.Context(), r.Loader, nil, l, painters[l].LayStory, page)
	}
	if p := turn(surface.Portrait, -1); p != 0 || len(a.Reading.Pictures) != 2 {
		t.Fatalf("page %d, pictures %v", p, a.Reading.Pictures)
	}
	b := r.next(t)
	if !r.Took(b) || !a.Shows(b, 0) || a.Shows(b, a.Laid.Pages()-1) {
		t.Error("the batch does not show on the first page alone")
	}
	r.Took(r.next(t)) // the page after's
	turn(surface.Portrait, 0)
	if len(a.Reading.Pictures) != 1 || a.Reading.View.Body[0].Picture == nil || a.Reading.View.Body[1] != (story.Block{}) {
		t.Errorf("blocks %+v", a.Reading.View.Body[:2])
	}
	if p := turn(surface.Landscape, a.Laid.Pages()*2); p != a.Laid.Pages()-1 || a.laidFor != surface.Landscape {
		t.Errorf("landscape shows page %d of %d", p, a.Laid.Pages())
	}
}
