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

// Item is one RSS item as the feed wrote it. Contents and Thumbnails are its
// Media RSS pictures (the Guardian's and the Independent's media:content,
// the BBC's and New Scientist's media:thumbnail); Encoded is its full HTML,
// where NASA puts its pictures.
type Item struct {
	Title       string  `xml:"title"`
	Description string  `xml:"description"`
	PubDate     string  `xml:"pubDate"`
	Link        string  `xml:"link"`
	Contents    []Media `xml:"http://search.yahoo.com/mrss/ content"`
	Thumbnails  []Media `xml:"http://search.yahoo.com/mrss/ thumbnail"`
	Encoded     string  `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
}

// Media is one Media RSS element as written: its width is the feed's text,
// read by the caller, so a feed writing nonsense there spoils no item.
type Media struct {
	URL    string `xml:"url,attr"`
	Width  string `xml:"width,attr"`
	Medium string `xml:"medium,attr"`
	Type   string `xml:"type,attr"`
}

// IsImage reports whether the element is a picture: Media RSS lets a feed
// name video or sound the same way, by its medium or its type.
func (m Media) IsImage() bool {
	return (m.Medium == "" || m.Medium == "image") && (m.Type == "" || strings.HasPrefix(m.Type, "image/"))
}

// Channel is a feed's title and its items, in the feed's order.
type Channel struct {
	Title string
	Items []Item
}

type rssDoc struct {
	XMLName xml.Name `xml:"rss"`
	Title   string   `xml:"channel>title"`
	Items   []Item   `xml:"channel>item"`
}

// Fetch reads the feed at url and returns its items, in the feed's order.
func Fetch(ctx context.Context, client *http.Client, url string) ([]Item, error) {
	ch, err := FetchChannel(ctx, client, url)
	return ch.Items, err
}

// FetchChannel reads the feed at url: its title and its items.
func FetchChannel(ctx context.Context, client *http.Client, url string) (Channel, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Channel{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Channel{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Channel{}, fmt.Errorf("feed %s: HTTP %d", url, resp.StatusCode)
	}
	var doc rssDoc
	if err := xml.NewDecoder(io.LimitReader(resp.Body, MaxBody)).Decode(&doc); err != nil {
		return Channel{}, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return Channel{Title: strings.TrimSpace(doc.Title), Items: doc.Items}, nil
}

// News reads headlines from any RSS 2.0 feed.
type News struct{ client *http.Client }

// NewNews builds the news source.
func NewNews(client *http.Client) News { return News{client: client} }

// Headlines returns every item of the feed at url with a title, each read
// as Headline reads it.
func (n News) Headlines(ctx context.Context, url string) ([]news.Headline, error) {
	items, err := Fetch(ctx, n.client, url)
	if err != nil {
		return nil, err
	}
	out := []news.Headline{}
	for _, it := range items {
		if h, ok := Headline(it); ok {
			out = append(out, h)
		}
	}
	return out, nil
}

// Headline is the item as a headline; ok is false for an item with no title.
// An unreadable date is left zero. A description is read as HTML, since the
// Guardian's and the Independent's are (measured 2026-12-21); it is kept as
// its text alone.
func Headline(it Item) (h news.Headline, ok bool) {
	title := strings.TrimSpace(it.Title)
	if title == "" {
		return news.Headline{}, false
	}
	link := strings.TrimSpace(it.Link)
	return news.Headline{
		Title: title, Description: markup.Fragment(it.Description, link), Published: parseDate(it.PubDate),
		Link: link,
	}, true
}

func parseDate(s string) time.Time {
	for _, layout := range []string{time.RFC1123, time.RFC1123Z} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}
