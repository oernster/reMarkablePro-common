package article

import (
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"remarkablepro-common/application/story"
	"remarkablepro-common/infrastructure/markup"
)

// Live blogs, measured on Guardian pages (2026-12-21): each update is an
// <article> of its own, with no <article> around them all. An update's
// <header> holds a <time> whose datetime attribute is the moment it was
// posted; when the update has a title, the header holds it in an <h2>. The first is a pinned
// copy of an update further down, without the <time>. Every other page
// measured, across every feed in the catalogue, had exactly one <article>.

// tops is every <article> inside no other <article>, in page order.
func tops(doc *html.Node) []*html.Node {
	var out []*html.Node
	markup.Walk(doc, func(n *html.Node) bool {
		if n.DataAtom == atom.Article {
			out = append(out, n)
			return false
		}
		return true
	})
	return out
}

// update is one live blog update as read: its heading part, its body and
// what makes it the same as another (its title and its body's words).
type update struct {
	heading story.Part
	body    []story.Part
	key     string
}

// live reads each update in page order: a heading part (its title, Posted
// set from its <time>), then its body by the rules. An update repeated word
// for word further down (the pinned copy) is left out in favour of the later
// one, which carries its time.
func live(updates []*html.Node, base *url.URL) []story.Part {
	all := make([]update, 0, len(updates))
	for _, u := range updates {
		h, b := updateHeading(u), body(u, base)
		all = append(all, update{heading: h, body: b, key: sameness(h.Text, b)})
	}
	var out []story.Part
	for i, u := range all {
		if slices.ContainsFunc(all[i+1:], func(later update) bool { return later.key == u.key }) {
			continue
		}
		if u.heading.Text != "" || !u.heading.Posted.IsZero() {
			out = append(out, u.heading)
		}
		out = append(out, u.body...)
	}
	return out
}

// updateHeading reads an update's title and posting time from its <header>.
// An update with no header gives an empty part, as does a header with neither.
func updateHeading(u *html.Node) story.Part {
	header := markup.Find(u, func(n *html.Node) bool { return n.DataAtom == atom.Header })
	if header == nil {
		return story.Part{}
	}
	var h story.Part
	if title := markup.Find(header, func(n *html.Node) bool { return n.DataAtom == atom.H2 }); title != nil {
		h.Text = markup.Text(title)
	}
	if stamp := markup.Find(header, func(n *html.Node) bool { return n.DataAtom == atom.Time }); stamp != nil {
		// A datetime that cannot be read leaves the update untimed.
		h.Posted, _ = time.Parse(time.RFC3339, markup.Attr(stamp, "datetime"))
	}
	return h
}

// sameness is what two copies of one update share: the title and the body's
// text and picture addresses, joined with a separator no page text holds.
func sameness(title string, body []story.Part) string {
	words := []string{title}
	for _, p := range body {
		words = append(words, p.Text, p.Picture)
	}
	return strings.Join(words, "\x00")
}
