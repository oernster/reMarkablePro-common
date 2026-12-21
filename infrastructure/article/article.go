// Package article reads a news story's text from its web page.
//
// Two rules, tried in order, both inside the page's <article> element:
//
//  1. Blocks marked data-block="text" give their paragraphs and blocks marked
//     data-block="subheadline" give their heading. Measured on three BBC
//     pages (2026-12-21): the story's body sits in exactly these blocks while
//     captions, bylines and links to other stories sit in other kinds.
//  2. Failing that, every <p> in the <article> outside a figure, aside or nav.
//     This general rule has not been measured against any particular site.
//
// A page with neither gives no paragraphs, which the application shows as
// "no article text".
package article

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// MaxBody caps a page before it is parsed; a measured BBC article page was
// 427,514 bytes.
const MaxBody = 4 << 20

// The data-block values of rule 1.
const (
	blockAttr       = "data-block"
	blockText       = "text"
	blockSubheading = "subheadline"
)

// Reader implements the application's ArticleSource over HTTP.
type Reader struct{ client *http.Client }

// New builds the reader.
func New(client *http.Client) Reader { return Reader{client: client} }

// Article fetches the page at link and reads its paragraphs.
func (r Reader) Article(ctx context.Context, link string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return Paragraphs(io.LimitReader(resp.Body, MaxBody))
}

// Paragraphs reads a page's story text by the two rules above.
func Paragraphs(page io.Reader) ([]string, error) {
	doc, err := html.Parse(page)
	if err != nil {
		return nil, err
	}
	art := find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Article })
	if art == nil {
		return nil, nil
	}
	if blocks := marked(art); len(blocks) > 0 {
		return blocks, nil
	}
	return plain(art), nil
}

// marked applies rule 1.
func marked(art *html.Node) []string {
	var out []string
	walk(art, func(n *html.Node) bool {
		switch attr(n, blockAttr) {
		case blockText:
			walk(n, func(p *html.Node) bool {
				if p.DataAtom == atom.P {
					out = appendText(out, p)
					return false
				}
				return true
			})
			return false
		case blockSubheading:
			out = appendText(out, n)
			return false
		}
		return true
	})
	return out
}

// plain applies rule 2.
func plain(art *html.Node) []string {
	var out []string
	walk(art, func(n *html.Node) bool {
		switch n.DataAtom {
		case atom.Figure, atom.Aside, atom.Nav:
			return false
		case atom.P:
			out = appendText(out, n)
			return false
		}
		return true
	})
	return out
}

// walk visits n's descendants in document order; visit returns false to
// skip a node's children.
func walk(n *html.Node, visit func(*html.Node) bool) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && !visit(c) {
			continue
		}
		walk(c, visit)
	}
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	var found *html.Node
	walk(n, func(c *html.Node) bool {
		if found == nil && match(c) {
			found = c
		}
		return found == nil
	})
	return found
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// appendText adds n's text with its white space collapsed; an element with no
// text adds nothing. Text runs join as the page wrote them, so a link inside a
// sentence keeps its punctuation; a line break counts as a space.
func appendText(out []string, n *html.Node) []string {
	var b strings.Builder
	var collect func(*html.Node)
	collect = func(c *html.Node) {
		switch {
		case c.Type == html.TextNode:
			b.WriteString(c.Data)
		case c.DataAtom == atom.Br:
			b.WriteByte(' ')
		}
		for k := c.FirstChild; k != nil; k = k.NextSibling {
			collect(k)
		}
	}
	collect(n)
	if text := strings.Join(strings.Fields(b.String()), " "); text != "" {
		return append(out, text)
	}
	return out
}
