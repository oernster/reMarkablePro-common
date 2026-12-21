// Package article reads a news story's text and pictures from its web page.
//
// Three rules, tried in order, all inside the page's <article> element:
//
//  1. Blocks marked data-block="text" give their paragraphs, blocks marked
//     data-block="subheadline" give their heading and blocks marked
//     data-block="image" give their picture. Measured on BBC pages
//     (2026-12-21): the story's body sits in exactly these blocks while
//     bylines and links to other stories sit in other kinds.
//  2. WordPress blocks: an element of class wp-block-paragraph gives its
//     text, one of class wp-block-heading its heading and one of class
//     wp-block-image its picture. Measured on New Scientist pages
//     (2026-12-21): the story's body sits in exactly these blocks while the
//     section label, adverts, links to other stories, the journal reference
//     and the author's card sit outside them.
//  3. Failing both, every <p> in the <article> outside a figure, aside or
//     nav, plus the picture of each figure that holds one. This general rule
//     has not been measured against any particular site.
//
// A picture is the widest entry of its <img>'s srcset, else its src, with
// the text of its <figcaption>. Text marked visually-hidden (written for
// screen readers, such as the BBC's "Image caption, ") is left out
// everywhere. A page with neither rule's text gives no parts, which the
// application shows as "no article text".
package article

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"remarkablepro-common/application/story"
)

// MaxBody caps a page before it is parsed; a measured BBC article page was
// 427,514 bytes.
const MaxBody = 4 << 20

// The data-block values of rule 1.
const (
	blockAttr       = "data-block"
	blockText       = "text"
	blockSubheading = "subheadline"
	blockImage      = "image"
	// The WordPress block classes of rule 2.
	wpParagraph = "wp-block-paragraph"
	wpHeading   = "wp-block-heading"
	wpImage     = "wp-block-image"
	// hiddenClass marks text shown to screen readers only.
	hiddenClass = "visually-hidden"
	// widthMark ends a srcset width, as in "pic.jpg 976w".
	widthMark = "w"
)

// Reader implements story.Source over HTTP.
type Reader struct{ client *http.Client }

// New builds the reader.
func New(client *http.Client) Reader { return Reader{client: client} }

// Article fetches the page at link and reads its parts.
func (r Reader) Article(ctx context.Context, link string) ([]story.Part, error) {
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
	return Parts(io.LimitReader(resp.Body, MaxBody), resp.Request.URL)
}

// Parts reads a page's story by the three rules above; base is the page's own
// address, against which a picture's address is read.
func Parts(page io.Reader, base *url.URL) ([]story.Part, error) {
	doc, err := html.Parse(page)
	if err != nil {
		return nil, err
	}
	art := find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Article })
	if art == nil {
		return nil, nil
	}
	for _, rule := range []func(*html.Node, *url.URL) []story.Part{marked, wordpress} {
		if parts := rule(art, base); hasText(parts) {
			return parts, nil
		}
	}
	return plain(art, base), nil
}

func hasText(parts []story.Part) bool {
	return slices.ContainsFunc(parts, func(p story.Part) bool { return p.Text != "" })
}

// marked applies rule 1.
func marked(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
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
		case blockImage:
			out = appendPicture(out, n, base)
			return false
		}
		return true
	})
	return out
}

// wordpress applies rule 2.
func wordpress(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
	walk(art, func(n *html.Node) bool {
		switch {
		case hasClass(n, wpParagraph), hasClass(n, wpHeading):
			out = appendText(out, n)
		case hasClass(n, wpImage):
			out = appendPicture(out, n, base)
		default:
			return true
		}
		return false
	})
	return out
}

// plain applies rule 3.
func plain(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
	walk(art, func(n *html.Node) bool {
		switch n.DataAtom {
		case atom.Figure:
			out = appendPicture(out, n, base)
			return false
		case atom.Aside, atom.Nav:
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

// hasClass reports whether name is one of n's classes.
func hasClass(n *html.Node, name string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), name)
}

// appendText adds n's text as a part; an element with no text adds nothing.
func appendText(out []story.Part, n *html.Node) []story.Part {
	if text := textOf(n); text != "" {
		return append(out, story.Part{Text: text})
	}
	return out
}

// textOf is n's visible text with its white space collapsed. Text runs join
// as the page wrote them, so a link inside a sentence keeps its punctuation;
// a line break counts as a space, as does the edge of a <div> or <p> (a
// caption's text and its credit sit in two); text for screen readers only is
// left out.
func textOf(n *html.Node) string {
	var b strings.Builder
	var collect func(*html.Node)
	collect = func(c *html.Node) {
		switch {
		case c.Type == html.TextNode:
			b.WriteString(c.Data)
		case c.DataAtom == atom.Br:
			b.WriteByte(' ')
		case hasClass(c, hiddenClass):
			return
		}
		block := c.DataAtom == atom.Div || c.DataAtom == atom.P
		if block {
			b.WriteByte(' ')
		}
		for k := c.FirstChild; k != nil; k = k.NextSibling {
			collect(k)
		}
		if block {
			b.WriteByte(' ')
		}
	}
	collect(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

// appendPicture adds the picture n holds, with its caption, as a part. An n
// with no <img> adds nothing; nor does one whose address cannot be read.
func appendPicture(out []story.Part, n *html.Node, base *url.URL) []story.Part {
	img := find(n, func(c *html.Node) bool { return c.DataAtom == atom.Img })
	if img == nil {
		return out
	}
	address := widest(attr(img, "srcset"))
	if address == "" {
		address = strings.TrimSpace(attr(img, "src"))
	}
	ref, err := url.Parse(address)
	if address == "" || err != nil {
		return out
	}
	part := story.Part{Picture: base.ResolveReference(ref).String()}
	if caption := find(n, func(c *html.Node) bool { return c.DataAtom == atom.Figcaption }); caption != nil {
		part.Caption = textOf(caption)
	}
	return append(out, part)
}

// widest is the address of a srcset's widest entry; the first entry when
// none states a width; "" for an empty srcset.
func widest(srcset string) string {
	best, bestW := "", -1
	for _, entry := range strings.Split(srcset, ",") {
		f := strings.Fields(entry)
		if len(f) == 0 {
			continue
		}
		w := 0
		if len(f) > 1 {
			w, _ = strconv.Atoi(strings.TrimSuffix(f[1], widthMark))
		}
		if w > bestW {
			best, bestW = f[0], w
		}
	}
	return best
}
