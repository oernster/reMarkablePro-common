// Package markup reads the words out of HTML: walking a parsed page, reading
// an element's attributes and classes and collecting the text a reader sees.
// The article reader uses it on story pages and the feed reader on the HTML
// some feeds put in an item's description.
package markup

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Classes whose text is never read.
const (
	// hiddenClass marks text shown to screen readers only, such as the
	// BBC's "Image caption, ".
	hiddenClass = "visually-hidden"
	// hiddenLabel marks a caption button's label, which NPR hides.
	hiddenLabel = "hide-caption"
)

// Walk visits n's element descendants in document order; visit returns false
// to skip an element's children.
func Walk(n *html.Node, visit func(*html.Node) bool) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && !visit(c) {
			continue
		}
		Walk(c, visit)
	}
}

// Find is the first element under n that match picks out; nil when none does.
func Find(n *html.Node, match func(*html.Node) bool) *html.Node {
	var found *html.Node
	Walk(n, func(c *html.Node) bool {
		if found == nil && match(c) {
			found = c
		}
		return found == nil
	})
	return found
}

// Attr is the value of n's attribute key; "" when n has none.
func Attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// HasClass reports whether name is one of n's classes.
func HasClass(n *html.Node, name string) bool {
	return slices.Contains(strings.Fields(Attr(n, "class")), name)
}

// Text is n's visible text with its white space collapsed. Text runs join as
// the page wrote them, so a link inside a sentence keeps its punctuation; a
// line break counts as a space, as does the edge of a <div>, <p> or <li> (a
// caption's text and its credit sit in two divs). Left out: text for screen
// readers only, a hidden button label, an <svg>'s text (an icon's title,
// such as the Guardian's "double quotation mark") and scripts and styles.
func Text(n *html.Node) string {
	var b strings.Builder
	var collect func(*html.Node)
	collect = func(c *html.Node) {
		switch {
		case c.Type == html.TextNode:
			b.WriteString(c.Data)
		case c.DataAtom == atom.Br:
			b.WriteByte(' ')
		case HasClass(c, hiddenClass), HasClass(c, hiddenLabel),
			c.DataAtom == atom.Svg, c.DataAtom == atom.Script, c.DataAtom == atom.Style:
			return
		}
		block := c.DataAtom == atom.Div || c.DataAtom == atom.P || c.DataAtom == atom.Li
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

// Fragment is the text of a piece of HTML, such as a feed item's
// description, with its character references read (&#8217; becomes ’).
// A link to self, the item's own page, is left out: the Guardian's feeds end
// every description with one, "Continue reading...". Plain text comes back
// as it was, its white space collapsed.
func Fragment(s, self string) string {
	// A strings.Reader never fails and the parser mends any markup, so Parse
	// has no error to give here.
	doc, _ := html.Parse(strings.NewReader(s))
	var own []*html.Node
	Walk(doc, func(n *html.Node) bool {
		if n.DataAtom == atom.A && self != "" && strings.TrimSpace(Attr(n, "href")) == self {
			own = append(own, n)
			return false
		}
		return true
	})
	for _, a := range own {
		a.Parent.RemoveChild(a)
	}
	return Text(doc)
}
