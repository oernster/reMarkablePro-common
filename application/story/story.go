// Package story composes a story's page: the full text and pictures read
// from its web page; when those cannot be had, the feed's summary with the
// reason. It depends on the shared domain and the standard library only.
package story

import (
	"context"
	"errors"
	"fmt"
	"image"
	"sync"
	"time"

	"remarkablepro-common/application/stamp"
	"remarkablepro-common/domain/news"
)

// Part is one piece of a story's body as its web page gives it, in order:
// a paragraph or subheading (Text), else a picture (Picture, its web address)
// with its caption, which may be empty. Posted is set only on the heading of
// a live blog's update: the moment it was posted, its Text the update's
// title (empty when it has none).
type Part struct {
	Text    string
	Picture string
	Caption string
	Posted  time.Time
}

// Source reads a story's body from its web page, in order; a page with no
// article text gives none and no error.
type Source interface {
	Article(ctx context.Context, link string) ([]Part, error)
}

// Pictures fetches and decodes the picture at a web address.
type Pictures interface {
	Picture(ctx context.Context, link string) (image.Image, error)
}

// Local converts an instant to the time zone the user reads in. The app
// passes its own conversion, so the zone changes in one place only.
type Local func(time.Time) time.Time

// Block is one piece of a story page's body: a paragraph (Text), which
// Heading sets as a heading, else a picture with its caption. Picture is nil
// for a paragraph and for a picture that could not be had, which shows its
// caption alone; one given a Size keeps that place on the page, so
// one still being fetched can be drawn once it is there.
type Block struct {
	Text    string
	Heading bool
	Picture image.Image
	Size    image.Point
	Caption string
}

// PictureSize is the block's Size, else its picture's own;
// none for a block without one.
func (b Block) PictureSize() image.Point {
	if b.Picture != nil && b.Size == (image.Point{}) {
		return b.Picture.Bounds().Size()
	}
	return b.Size
}

// View is one story's page, already worded. Note is empty when the full text
// is shown; otherwise it says what is shown instead and why.
type View struct {
	Title     string
	Published string
	Body      []Block
	Note      string
}

// postedMark parts an update's time from its title: "10:13 · Title".
const postedMark = " · "

// MaxPictures is the most pictures one story fetches; the rest are left out.
// The BBC pages measured held one or two (2026-12-21); the cap stops a page
// naming hundreds from holding the story page for their fetches.
const MaxPictures = 12

// Wording of the story page's notes.
const (
	Fetching      = "Fetching the full text"
	NoFullText    = "The full text could not be read: "
	reasonNoLink  = "the headline has no web link"
	reasonNoText  = "the page holds no article text"
	reasonNoFetch = "the page could not be fetched"
)

// Waiting is the page shown while the full text is fetched: the feed's
// summary under a note saying the rest is on its way.
func Waiting(local Local, h news.Headline) View {
	return summary(local, h, Fetching)
}

// Compose fetches the story's text, then its pictures at once. When there is
// no text to show it falls back to the feed's summary with the reason. The
// error is what failed, for the log: the page's fetch; else each picture that
// could not be had (the page still shows, with that picture's caption alone);
// nil otherwise.
func Compose(ctx context.Context, src Source, pics Pictures, local Local, h news.Headline) (View, error) {
	if !news.IsWebLink(h.Link) {
		return summary(local, h, NoFullText+reasonNoLink), nil
	}
	parts, err := src.Article(ctx, h.Link)
	if err != nil {
		return summary(local, h, NoFullText+reasonNoFetch), fmt.Errorf("story %s: %w", h.Link, err)
	}
	if !hasText(parts) {
		return summary(local, h, NoFullText+reasonNoText), nil
	}
	v := summary(local, h, "")
	v.Body, err = blocks(ctx, pics, local, parts)
	if err != nil {
		err = fmt.Errorf("story %s: %w", h.Link, err)
	}
	return v, err
}

func hasText(parts []Part) bool {
	for _, p := range parts {
		if p.Text != "" {
			return true
		}
	}
	return false
}

// blocks turns parts into the page's blocks, fetching up to MaxPictures
// pictures at once. An update's heading reads its time in the user's zone,
// then its title. A picture whose address is not a web link keeps its
// caption alone, as does one whose fetch fails or panics; each failure joins
// the error.
func blocks(ctx context.Context, pics Pictures, local Local, parts []Part) ([]Block, error) {
	// The capacity is fixed up front so appending never moves the blocks a
	// fetch is writing into.
	out := make([]Block, 0, len(parts))
	errs := make([]error, len(parts))
	var wg sync.WaitGroup
	pictures := 0
	for _, part := range parts {
		if part.Picture == "" {
			out = append(out, Block{Text: headed(local, part)})
			continue
		}
		if pictures == MaxPictures {
			continue
		}
		pictures++
		out = append(out, Block{Caption: part.Caption})
		if !news.IsWebLink(part.Picture) {
			continue
		}
		block, failed, link := &out[len(out)-1], &errs[len(out)-1], part.Picture
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					*failed = fmt.Errorf("picture %s: %v", link, r)
				}
			}()
			img, err := pics.Picture(ctx, link)
			if err != nil {
				*failed = fmt.Errorf("picture %s: %w", link, err)
				return
			}
			block.Picture = img
		}()
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

// headed is a part's text, led by its posting time when it has one.
func headed(local Local, p Part) string {
	if p.Posted.IsZero() {
		return p.Text
	}
	clock := local(p.Posted).Format(stamp.Clock)
	if p.Text == "" {
		return clock
	}
	return clock + postedMark + p.Text
}

func summary(local Local, h news.Headline, note string) View {
	v := View{Title: h.Title, Note: note}
	if !h.Published.IsZero() {
		v.Published = local(h.Published).Format(stamp.Published)
	}
	if h.Description != "" {
		v.Body = []Block{{Text: h.Description}}
	}
	return v
}
