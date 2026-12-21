// Package article reads a news story's text and pictures from its web page.
//
// Four rules, tried in order, inside the page's <article> element (a page
// with several, a live blog, is read an update at a time, as live.go says):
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
//  3. Inside each element of class storytext: every <p> but a disclaimer,
//     every heading of class edTag and the picture of every image bucket,
//     its caption read from its element of class caption; other buckets
//     (links to other stories) and asides (sponsor messages) are left out.
//     Measured on NPR pages (2026-12-21): the story and any transcript sit
//     in storytext while the byline and the funding notice sit outside it
//     and a transcript closes with its copyright and accuracy disclaimers.
//  4. Failing all three, every <p> in the <article> outside a figure, aside
//     or nav, plus the picture of each figure that holds one; inside the
//     summary under the headline (data-gu-name="standfirst", measured on
//     Guardian pages), a list of links is left out. A <p> whose words are
//     all links, separators aside, is navigation and left out (the Evening
//     Standard's "News | UK" above its headline, measured 2026-12-21; no
//     paragraph of the Guardian, Independent, iNews, Metro, Mirror or Wired
//     pages measured the same day was lost by it). Beyond that, this
//     general rule has not been measured against any particular site.
//
// A picture is the widest entry of its <img>'s srcset, else its src, with
// the text of its caption; an <img> inside an <aside> or a card linking to
// another story (data-component="rich-link", measured on Guardian pages) is
// that story's thumbnail, never this one's picture. Text marked
// visually-hidden (written for screen readers, such as the BBC's "Image
// caption, ") or hide-caption (NPR's "hide caption" button label) is left
// out everywhere, as is the text of an <svg> (an icon's title, such as the
// Guardian's "double quotation mark"). A page with neither rule's text gives no parts, which the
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
	"remarkablepro-common/infrastructure/markup"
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
	// The NPR classes of rule 3.
	storyText  = "storytext"
	bucket     = "bucketwrap"
	bucketPic  = "image"
	heading    = "edTag"
	disclaimer = "disclaimer"
	nprCaption = "caption"
	// The Guardian marks of rule 4 and of pictures.
	guName     = "data-gu-name"
	standfirst = "standfirst"
	component  = "data-component"
	richLink   = "rich-link"
	// widthMark ends a srcset width, as in "pic.jpg 976w".
	widthMark = "w"
	// navSeparators stand between the links of a navigation paragraph.
	navSeparators = "|/>·•›"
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

// Parts reads a page's story by the four rules above; base is the page's own
// address, against which a picture's address is read.
func Parts(page io.Reader, base *url.URL) ([]story.Part, error) {
	doc, err := html.Parse(page)
	if err != nil {
		return nil, err
	}
	switch arts := tops(doc); len(arts) {
	case 0:
		return nil, nil
	case 1:
		return body(arts[0], base), nil
	default:
		return live(arts, base), nil
	}
}

// body reads one <article> by the first of the four rules that finds text.
func body(art *html.Node, base *url.URL) []story.Part {
	for _, rule := range []func(*html.Node, *url.URL) []story.Part{marked, wordpress, storytext} {
		if parts := rule(art, base); hasText(parts) {
			return parts
		}
	}
	return plain(art, base)
}

func hasText(parts []story.Part) bool {
	return slices.ContainsFunc(parts, func(p story.Part) bool { return p.Text != "" })
}

// marked applies rule 1.
func marked(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
	markup.Walk(art, func(n *html.Node) bool {
		switch markup.Attr(n, blockAttr) {
		case blockText:
			markup.Walk(n, func(p *html.Node) bool {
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
			out = appendPicture(out, n, base, isFigcaption)
			return false
		}
		return true
	})
	return out
}

// wordpress applies rule 2.
func wordpress(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
	markup.Walk(art, func(n *html.Node) bool {
		switch {
		case markup.HasClass(n, wpParagraph), markup.HasClass(n, wpHeading):
			out = appendText(out, n)
		case markup.HasClass(n, wpImage):
			out = appendPicture(out, n, base, isFigcaption)
		default:
			return true
		}
		return false
	})
	return out
}

// storytext applies rule 3.
func storytext(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
	markup.Walk(art, func(n *html.Node) bool {
		if !markup.HasClass(n, storyText) {
			return true
		}
		markup.Walk(n, func(c *html.Node) bool {
			switch {
			case markup.HasClass(c, bucket):
				if markup.HasClass(c, bucketPic) {
					out = appendPicture(out, c, base, func(k *html.Node) bool { return markup.HasClass(k, nprCaption) })
				}
			case c.DataAtom == atom.Aside, markup.HasClass(c, disclaimer):
			case c.DataAtom == atom.P, markup.HasClass(c, heading):
				out = appendText(out, c)
			default:
				return true
			}
			return false
		})
		return false
	})
	return out
}

// plain applies rule 4.
func plain(art *html.Node, base *url.URL) []story.Part {
	var out []story.Part
	markup.Walk(art, func(n *html.Node) bool {
		switch {
		case n.DataAtom == atom.Figure:
			out = appendPicture(out, n, base, isFigcaption)
		case n.DataAtom == atom.Aside, n.DataAtom == atom.Nav:
		case markup.Attr(n, guName) == standfirst:
			markup.Walk(n, func(c *html.Node) bool {
				switch c.DataAtom {
				case atom.Ul, atom.Ol:
				case atom.P:
					out = appendText(out, c)
				default:
					return true
				}
				return false
			})
		case n.DataAtom == atom.P && !linksOnly(n):
			out = appendText(out, n)
		case n.DataAtom == atom.P:
		default:
			return true
		}
		return false
	})
	return out
}

// linksOnly reports whether every word of p sits inside a link, separators
// aside: a paragraph of navigation rather than of the story.
func linksOnly(p *html.Node) bool {
	links, own := false, false
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch {
			case c.DataAtom == atom.A:
				links = true
			case c.Type == html.TextNode:
				own = own || strings.Trim(c.Data, navSeparators+" \t\n\u00a0") != ""
			default:
				visit(c)
			}
		}
	}
	visit(p)
	return links && !own
}

// appendText adds n's text as a part; an element with no text adds nothing.
func appendText(out []story.Part, n *html.Node) []story.Part {
	if text := markup.Text(n); text != "" {
		return append(out, story.Part{Text: text})
	}
	return out
}

func isFigcaption(n *html.Node) bool { return n.DataAtom == atom.Figcaption }

// appendPicture adds the picture n holds, with the text of the first element
// isCaption picks out, as a part. An n with no <img> adds nothing; nor does
// one whose address cannot be read.
func appendPicture(out []story.Part, n *html.Node, base *url.URL, isCaption func(*html.Node) bool) []story.Part {
	img := ownImage(n)
	if img == nil {
		return out
	}
	address := widest(markup.Attr(img, "srcset"))
	if address == "" {
		address = strings.TrimSpace(markup.Attr(img, "src"))
	}
	ref, err := url.Parse(address)
	if address == "" || err != nil {
		return out
	}
	part := story.Part{Picture: base.ResolveReference(ref).String()}
	if caption := markup.Find(n, isCaption); caption != nil {
		part.Caption = markup.Text(caption)
	}
	return append(out, part)
}

// ownImage is the first <img> under n outside any <aside> or card linking
// to another story; nil when there is none.
func ownImage(n *html.Node) *html.Node {
	var img *html.Node
	markup.Walk(n, func(c *html.Node) bool {
		switch {
		case img != nil, c.DataAtom == atom.Aside, markup.Attr(c, component) == richLink:
			return false
		case c.DataAtom == atom.Img:
			img = c
			return false
		}
		return true
	})
	return img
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
