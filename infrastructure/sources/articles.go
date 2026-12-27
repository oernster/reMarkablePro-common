package sources

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/markup"
	"remarkablepro-common/infrastructure/webjson"
)

const (
	service = "Wikipedia"
	// longest is more than any article measured.
	longest = 8 << 20
	ten     = 10
)

// Page is an article as it stood at a revision: its title and its words as Plain has them.
type Page struct{ Title, Plain string }

// Pages reads an article at a revision.
type Pages interface {
	Page(ctx context.Context, revision int64) (Page, error)
}

// Wiki reads them from the wiki whose API is at API.
type Wiki struct {
	Client *http.Client
	API    string
}

// Page answers Pages. Tables are read as well, since some sentences stand in one.
func (w Wiki) Page(ctx context.Context, revision int64) (Page, error) {
	query := url.Values{
		"action": {"parse"}, "oldid": {strconv.FormatInt(revision, ten)}, "prop": {"text|revid"}, "format": {"json"}, "formatversion": {"2"},
		"disableeditsection": {"1"}, "disablelimitreport": {"1"}, "disabletoc": {"1"},
	}
	var got struct {
		Error struct{ Info string }
		Parse struct {
			Title, Text string
			RevID       int64
		}
	}
	if err := webjson.GetWithin(ctx, w.Client, service, w.API+"?"+query.Encode(), nil, longest, &got); err != nil {
		return Page{}, err
	}
	if got.Parse.RevID != revision {
		return Page{}, fmt.Errorf("%w: revision %d was asked for, %d came %s", ErrSource, revision, got.Parse.RevID, got.Error.Info)
	}
	doc, err := html.Parse(strings.NewReader(got.Parse.Text))
	if err != nil {
		return Page{}, err
	}
	return Page{Title: got.Parse.Title, Plain: tight(seen(doc))}, nil
}

// unread are the classes of what is on a page and is no word of its sentences: the marks of
// references and remarks, the button that plays a sound.
var unread = []string{"reference", "Inline-Template", "noprint", "ext-phonos", "ext-phonos-attribution"}

// seen is what a reader sees of a page, bar those.
func seen(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.DataAtom == atom.Style || n.DataAtom == atom.Script || slices.ContainsFunc(unread, func(c string) bool { return markup.HasClass(n, c) }) {
		return ""
	}
	var out strings.Builder
	for c := range n.ChildNodes() {
		out.WriteString(seen(c))
	}
	return out.String()
}

// Check holds every sentence of some passages to its article's revision. It answers every
// fault there is, each with the key of its passage.
func Check(ctx context.Context, from Pages, of map[string]passage.Passage) (faults error) {
	for _, key := range slices.Sorted(maps.Keys(of)) {
		p := of[key]
		page, err := from.Page(ctx, p.Revision)
		if err == nil && page.Title != p.Article {
			err = fmt.Errorf("%w: %d is of %q, not of %q", ErrSource, p.Revision, page.Title, p.Article)
		}
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			continue
		}
		for _, s := range p.Sentences {
			if !strings.Contains(page.Plain, tight(s)) {
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %q", key, ErrSource, s))
			}
		}
	}
	return faults
}

// Sentences is how many some passages hold.
func Sentences(of map[string]passage.Passage) (n int) {
	for _, p := range of {
		n += len(p.Sentences)
	}
	return n
}
