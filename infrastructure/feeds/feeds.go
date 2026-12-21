// Package feeds reads RSS 2.0 feeds. News turns a feed's items into
// headlines; Fetch gives any other reader of RSS (an app's weather warnings,
// say) the same parser.
package feeds

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/markup"
)

// BBCTopStoriesURL is the feed a new install starts on.
const BBCTopStoriesURL = "https://feeds.bbci.co.uk/news/rss.xml"

// MaxBody caps a feed before it is parsed; the BBC feed is about 26 KB.
const MaxBody = 2 << 20

// ErrMalformed reports a document that is not an RSS feed.
var ErrMalformed = errors.New("malformed RSS feed")

// Item is one RSS item as the feed wrote it.
type Item struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Link        string `xml:"link"`
}

type rssDoc struct {
	XMLName xml.Name `xml:"rss"`
	Items   []Item   `xml:"channel>item"`
}

// Fetch reads the feed at url and returns its items, in the feed's order.
func Fetch(ctx context.Context, client *http.Client, url string) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed %s: HTTP %d", url, resp.StatusCode)
	}
	var doc rssDoc
	if err := xml.NewDecoder(io.LimitReader(resp.Body, MaxBody)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return doc.Items, nil
}

// News reads headlines from any RSS 2.0 feed.
type News struct{ client *http.Client }

// NewNews builds the news source.
func NewNews(client *http.Client) News { return News{client: client} }

// Headlines returns every item of the feed at url with a title; an
// unreadable date is left zero. A description is read as HTML, since the
// Guardian's and the Independent's are (measured 2026-12-21); it is kept as
// its text alone.
func (n News) Headlines(ctx context.Context, url string) ([]news.Headline, error) {
	items, err := Fetch(ctx, n.client, url)
	if err != nil {
		return nil, err
	}
	out := []news.Headline{}
	for _, it := range items {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		link := strings.TrimSpace(it.Link)
		out = append(out, news.Headline{
			Title: title, Description: markup.Fragment(it.Description, link), Published: parseDate(it.PubDate),
			Link: link,
		})
	}
	return out, nil
}

func parseDate(s string) time.Time {
	for _, layout := range []string{time.RFC1123, time.RFC1123Z} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}
