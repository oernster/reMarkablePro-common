package testkit

import (
	"context"
	"errors"
	"image"
	"strings"
	"sync"

	"remarkablepro-common/domain/article"
)

// ErrDown is what the pretend network and library fail with.
var ErrDown = errors.New("down")

// Library keeps articles in memory.
type Library struct {
	mu   sync.Mutex
	held map[string]article.Article
	boom string
	// full is what saving answers; none when nil.
	full error
}

// NewLibrary is a library with nothing in it.
func NewLibrary() *Library { return &Library{held: map[string]article.Article{}} }

// Boom makes reading the article titled title panic; empty ends that.
func (l *Library) Boom(title string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.boom = title
}

// Fill makes saving answer err, as a full tablet does; nil ends that.
func (l *Library) Fill(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.full = err
}

// Has, Load, Save and Entries are the library an app reads.
func (l *Library) Has(title string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.held[title]
	return ok
}

func (l *Library) Load(title string) (article.Article, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if title == l.boom {
		panic("library bug")
	}
	a, ok := l.held[title]
	if !ok {
		return a, ErrDown
	}
	return a, nil
}

func (l *Library) Save(a article.Article) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.full != nil {
		return l.full
	}
	l.held[a.Topic.Title] = a
	return nil
}

func (l *Library) Entries() []article.Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []article.Entry
	for _, a := range l.held {
		out = append(out, a.Entry())
	}
	return out
}

// Drop takes the article titled title away.
func (l *Library) Drop(title string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.held, title)
}

// Web is Wikipedia with its pictures. Change its fields through Set once the
// app has started.
type Web struct {
	mu sync.Mutex
	// Err is what every request answers; none when nil.
	Err error
	// Held keeps requests waiting until it is closed.
	Held chan struct{}
	// Boom makes a request panic.
	Boom bool
	// Bad is the end of a link that has no picture.
	Bad string
	// Kept are the links whose pictures have been fetched.
	Kept map[string]bool
	// Asked counts the requests made.
	Asked int
}

// NewWeb is a network that answers.
func NewWeb() *Web { return &Web{Kept: map[string]bool{}} }

// Set changes the network while the app runs.
func (w *Web) Set(change func(*Web)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	change(w)
}

// Requests is how many have been made.
func (w *Web) Requests() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Asked
}

func (w *Web) wait(ctx context.Context) error {
	w.mu.Lock()
	w.Asked++
	err, held, boom := w.Err, w.Held, w.Boom
	w.mu.Unlock()
	if boom {
		panic("web bug")
	}
	if held != nil {
		select {
		case <-held:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err != nil {
		return err
	}
	return ctx.Err()
}

const paragraph = "Words of the article that go on for long enough to fill several lines of the page it is read on, whichever way the tablet is held."

// Article is several pages of words about t, with a picture at the start and
// one at the end.
func (w *Web) Article(ctx context.Context, t article.Topic) (article.Article, error) {
	if err := w.wait(ctx); err != nil {
		return article.Article{}, err
	}
	pic := func(n string) article.Picture {
		return article.Picture{Name: t.Title + n, Link: PictureLink(t.Title + n), Licence: "CC0", Width: 40, Height: 30}
	}
	a := article.Article{Topic: t, Name: t.Title, Short: "About it", Main: pic(".jpg")}
	const paragraphs = 40
	for range paragraphs {
		a.Parts = append(a.Parts, article.Part{Text: paragraph})
	}
	a.Parts = append(a.Parts, article.Part{Picture: pic(LastPicture)})
	return a, nil
}

// LastPicture ends the name of an article's last picture.
const LastPicture = " last.jpg"

// PictureLink is where the picture called name is.
func PictureLink(name string) string { return "https://example.com/" + name }

// Has reports whether link's picture has been fetched.
func (w *Web) Has(link string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Kept[link]
}

// Picture fetches link's picture unless it has been.
func (w *Web) Picture(ctx context.Context, link string) (image.Image, error) {
	if !w.Has(link) {
		if err := w.wait(ctx); err != nil {
			return nil, err
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.Bad != "" && strings.HasSuffix(link, w.Bad) {
		return nil, ErrDown
	}
	w.Kept[link] = true
	return image.NewRGBA(image.Rect(0, 0, 4, 3)), nil
}
