// Package reading is how an app reads encyclopaedia articles: fetched once,
// kept with their pictures, then worded for the reader with their credits. It
// reaches the network and the disk only through the ports below.
package reading

import (
	"context"
	"errors"
	"fmt"
	"image"
	"path"
	"strings"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/article"
)

// The network's pace, for every app that reads articles.
const (
	FetchTimeout = 20 * time.Second
	// FetchGap is the least time between two requests to one source.
	FetchGap = 5 * time.Second
	// FetchPatience is the longest wait a source may ask for that is waited out
	// at once rather than taken as a refusal.
	FetchPatience = time.Minute
	// RetryAfter is how long a source that refused is left alone.
	RetryAfter = 30 * time.Minute
)

// GiveUpAfter is how many fetches in a row may fail for a reason other than
// having nothing to give before the network is taken to be down.
const GiveUpAfter = 3

// ErrNoArticle is a topic the source has no words for.
var ErrNoArticle = errors.New("no article")

// ErrRefused is a source asking to be left alone for a while.
var ErrRefused = errors.New("the source refused")

// ErrNotKept is an article that came but could not be saved on the tablet.
var ErrNotKept = errors.New("not saved")

// SaysNotKept tells a reader of ErrNotKept. The usual reason is a full tablet, which is
// asked and not claimed: nothing here has looked.
const SaysNotKept = "Not saved: is the tablet full?"

// Source reads a topic's article from the web, its pictures named but not
// fetched. A topic with none gives an error wrapping ErrNoArticle.
type Source interface {
	Article(ctx context.Context, t article.Topic) (article.Article, error)
}

// Library keeps articles on the tablet. It is used by a run loop and the
// fetching beside it at once.
type Library interface {
	Has(title string) bool
	Load(title string) (article.Article, error)
	Save(a article.Article) error
	// Entries are every kept article's line, in no order.
	Entries() []article.Entry
}

// Pictures are the articles' pictures: kept ones read from the tablet, any
// other fetched and kept.
type Pictures interface {
	story.Pictures
	Has(link string) bool
}

// Stock fetches articles and pictures and keeps them.
type Stock struct {
	Source   Source
	Library  Library
	Pictures Pictures
	Log      logging.Logger
}

// Fetch has t's words kept, fetching them. A failure to keep them is an error
// wrapping ErrNotKept.
func (s Stock) Fetch(ctx context.Context, t article.Topic) error {
	a, err := s.Source.Article(ctx, t)
	if err != nil {
		return err
	}
	return s.Save(a)
}

// Save keeps a's words; a failure is an error wrapping ErrNotKept.
func (s Stock) Save(a article.Article) error {
	if err := s.Library.Save(a); err != nil {
		return fmt.Errorf("%w: %q: %w", ErrNotKept, a.Topic.Title, err)
	}
	return nil
}

// Kept is the kept article titled title; a failure to read it is logged.
func (s Stock) Kept(title string) (article.Article, bool) { return Load(s.Library, s.Log, title) }

// Load is the article titled title as lib keeps it; a failure to read it is
// logged.
func Load(lib Library, log logging.Logger, title string) (article.Article, bool) {
	a, err := lib.Load(title)
	if err != nil {
		log.Printf("reading %q: %v", title, err)
		return article.Article{}, false
	}
	return a, true
}

// Keep fetches p unless it is kept, logging a failure.
func (s Stock) Keep(ctx context.Context, p article.Picture) error {
	if s.Pictures.Has(p.Link) {
		return nil
	}
	_, err := s.Pictures.Picture(ctx, p.Link)
	if err != nil && ctx.Err() == nil {
		s.Log.Printf("picture %s: %v", p.Name, err)
	}
	return err
}

// Ended reports whether to stop asking after err: the run is over, else the
// source refuses.
func Ended(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, ErrRefused)
}

// Bodies fetches every picture the topics' articles show, so they can be read
// with the network off. It stops when the source refuses and after several
// failures in a row.
func (s Stock) Bodies(ctx context.Context, topics []article.Topic) {
	failed := 0
	for _, t := range topics {
		a, ok := s.Kept(t.Title)
		if !ok {
			continue
		}
		for _, p := range a.Pictures() {
			err := s.Keep(ctx, p)
			if Ended(ctx, err) {
				return
			}
			if err == nil {
				failed = 0
				continue
			}
			if failed++; failed == GiveUpAfter {
				return
			}
		}
	}
}

// An article's credits.
const (
	creditsTitle    = "Credits"
	wordsCredit     = "Words: \"%s\", Wikipedia, revision %d, CC BY-SA 4.0. %s"
	pictureCredit   = "Picture: \"%s\". %s. %s."
	authorNotStated = "author not stated"
)

// Reading is an article's page, worded. Pictures are the pictures of the
// view's body by their place in it.
type Reading struct {
	article.Entry
	View     story.View
	Pictures map[int]article.Picture
}

// Entry is e with the letters has says the font lacks left out.
func Entry(e article.Entry, has func(rune) bool) article.Entry {
	e.Name, e.Short = article.Drawable(e.Name, has), article.Drawable(e.Short, has)
	return e
}

// Word words a, its pictures holding their places until they are read, the
// letters has says the font lacks left out, its credits last.
func Word(a article.Article, has func(rune) bool) Reading {
	r := Reading{Entry: Entry(a.Entry(), has), Pictures: map[int]article.Picture{}}
	r.View.Title = r.Name
	for _, p := range a.Body() {
		switch {
		case p.Text != "":
			if t := article.Drawable(p.Text, has); t != "" {
				r.View.Body = append(r.View.Body, story.Block{Text: t, Heading: p.Heading})
			}
		case p.Picture.Usable():
			r.Pictures[len(r.View.Body)] = p.Picture
			r.View.Body = append(r.View.Body, story.Block{Size: image.Pt(p.Picture.Width, p.Picture.Height), Caption: article.Drawable(p.Picture.Caption, has)})
		}
	}
	r.View.Body = append(r.View.Body, credits(a, has)...)
	return r
}

// credits are an article's last paragraphs: where its words and each of its
// pictures come from.
func credits(a article.Article, has func(rune) bool) []story.Block {
	out := []story.Block{
		{Text: creditsTitle, Heading: true},
		{Text: article.Drawable(fmt.Sprintf(wordsCredit, article.Drawable(a.Name, has), a.Revision, a.Address), has)},
	}
	for _, p := range a.Pictures() {
		author := article.Drawable(p.Author, has)
		if author == "" {
			author = authorNotStated
		}
		name := strings.TrimSuffix(p.Name, path.Ext(p.Name))
		out = append(out, story.Block{Text: article.Drawable(fmt.Sprintf(pictureCredit, name, strings.TrimSuffix(author, "."), p.Licence), has)})
	}
	return out
}
