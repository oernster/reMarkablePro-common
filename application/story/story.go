// Package story composes a story's page: the full text read from its web
// page or, when that cannot be had, the feed's summary with the reason. It
// depends on the shared domain and the standard library only.
package story

import (
	"context"
	"fmt"
	"time"

	"remarkablepro-common/application/stamp"
	"remarkablepro-common/domain/news"
)

// Source reads a story's text from its web page as paragraphs, in order; a
// page with no article text gives none and no error.
type Source interface {
	Article(ctx context.Context, link string) ([]string, error)
}

// Local converts an instant to the time zone the owner reads in. The app
// passes its own conversion, so the zone changes in one place only.
type Local func(time.Time) time.Time

// View is one story's page, already worded. Note is empty when the full text
// is shown; otherwise it says what is shown instead and why.
type View struct {
	Title      string
	Published  string
	Paragraphs []string
	Note       string
}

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

// Compose fetches the story's text. When there is none to show it falls back
// to the feed's summary with the reason. The error is the fetch failure for
// the log; nil otherwise.
func Compose(ctx context.Context, src Source, local Local, h news.Headline) (View, error) {
	if !news.IsWebLink(h.Link) {
		return summary(local, h, NoFullText+reasonNoLink), nil
	}
	paragraphs, err := src.Article(ctx, h.Link)
	if err != nil {
		return summary(local, h, NoFullText+reasonNoFetch), fmt.Errorf("story %s: %w", h.Link, err)
	}
	if len(paragraphs) == 0 {
		return summary(local, h, NoFullText+reasonNoText), nil
	}
	v := summary(local, h, "")
	v.Paragraphs = paragraphs
	return v, nil
}

func summary(local Local, h news.Headline, note string) View {
	v := View{Title: h.Title, Note: note}
	if !h.Published.IsZero() {
		v.Published = local(h.Published).Format(stamp.Published)
	}
	if h.Description != "" {
		v.Paragraphs = []string{h.Description}
	}
	return v
}
