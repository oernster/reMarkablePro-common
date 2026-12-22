package wikipedia

import (
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"remarkablepro-common/infrastructure/markup"

	"remarkablepro-common/domain/article"
)

// endings are the sections left out, in small letters.
var endings = []string{
	"see also", "notes", "references", "sources", "bibliography", "further reading", "external links",
	"citations", "footnotes", "explanatory notes", "notes and references", "references and notes",
	"works cited", "general references", "general and cited references",
}

// leftOut are the classes of elements that are not the article's words:
// information boxes, navigation, notices and what only a browser shows.
var leftOut = []string{
	"infobox", "navbox", "hatnote", "noprint", "metadata", "reflist", "references", "mw-references-wrap",
	"shortdescription", "toc", "sidebar", "side-box", "portal-bar", "ambox", "mw-empty-elt", "mw-editsection",
	"reference", "Inline-Template", "authority-control",
}

// bullet starts each entry of a list.
const bullet = "• "

// page reads an article's parts out of its HTML. Each picture is named only;
// its address and credits are asked for afterwards.
type page struct {
	parts []article.Part
	// levels are the headings' levels by their place in parts.
	levels map[int]int
	// ending is the level of the heading whose section is being left out; 0
	// for none.
	ending int
	// unwritten counts the equations that could not be written.
	unwritten int
}

// parse reads an article's HTML.
func parse(source string) page {
	// A strings.Reader never fails and the parser mends any markup.
	doc, _ := html.Parse(strings.NewReader(source))
	p := page{levels: map[int]int{}}
	p.walk(doc)
	p.dropEmptyHeadings()
	return p
}

func skipped(n *html.Node) bool {
	switch n.DataAtom {
	case atom.Table, atom.Style, atom.Script, atom.Noscript, atom.Link, atom.Meta:
		return true
	}
	classes := strings.Fields(markup.Attr(n, "class"))
	return slices.ContainsFunc(classes, func(c string) bool { return slices.Contains(leftOut, c) }) ||
		strings.Contains(strings.ReplaceAll(markup.Attr(n, "style"), " ", ""), "display:none") ||
		markup.Attr(n, "id") == "coordinates"
}

func (p *page) walk(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && !skipped(c) {
			p.element(c)
		}
	}
}

func (p *page) element(n *html.Node) {
	if level := headingLevel(n); level > 0 {
		p.heading(level, p.words(n))
		return
	}
	if p.ending > 0 {
		// Only a heading ends a section left out; one may sit inside this.
		p.walk(n)
		return
	}
	switch {
	case n.DataAtom == atom.P, n.DataAtom == atom.Dt, n.DataAtom == atom.Dd:
		p.paragraph("", n)
	case n.DataAtom == atom.Blockquote:
		if markup.Find(n, func(c *html.Node) bool { return c.DataAtom == atom.P }) == nil {
			p.paragraph("", n)
			return
		}
		p.walk(n)
	case n.DataAtom == atom.Figure, markup.HasClass(n, "gallerybox"), markup.HasClass(n, "tsingle"):
		p.picture(n)
	case n.DataAtom == atom.Li:
		p.paragraph(bullet, n)
	case markup.HasClass(n, "thumb") && !markup.HasClass(n, "tmulti"):
		p.picture(n)
	default:
		p.walk(n)
	}
}

// headingLevel is 1 to 6 for a heading, 0 for anything else.
func headingLevel(n *html.Node) int {
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return int(n.Data[1] - '0')
	}
	return 0
}

// heading starts a section, unless it is one left out or inside one.
func (p *page) heading(level int, title string) {
	if p.ending > 0 && level > p.ending {
		return
	}
	p.ending = 0
	if slices.Contains(endings, strings.ToLower(title)) {
		p.ending = level
		return
	}
	if title != "" {
		p.levels[len(p.parts)] = level
		p.parts = append(p.parts, article.Part{Text: title, Heading: true})
	}
}

// paragraph adds n's words behind start, then the lists inside it, each
// entry a paragraph of its own.
func (p *page) paragraph(start string, n *html.Node) {
	if words := p.words(n); words != "" && words != "." {
		p.parts = append(p.parts, article.Part{Text: start + words})
	}
	markup.Walk(n, func(c *html.Node) bool {
		if isList(c) {
			p.walk(c)
			return false
		}
		return true
	})
}

func isList(n *html.Node) bool {
	return n.DataAtom == atom.Ul || n.DataAtom == atom.Ol || n.DataAtom == atom.Dl
}

// captionClasses hold a picture's words where it is not a figure.
var captionClasses = []string{"gallerytext", "thumbcaption"}

// picture adds the picture n shows with its caption, if it is one the wiki
// has a page for.
func (p *page) picture(n *html.Node) {
	link := markup.Find(n, func(c *html.Node) bool { return markup.HasClass(c, "mw-file-description") })
	if link == nil {
		return
	}
	name := fileName(markup.Attr(link, "href"))
	if name == "" {
		return
	}
	pic := article.Picture{Name: name}
	if words := markup.Find(n, func(c *html.Node) bool {
		return c.DataAtom == atom.Figcaption || slices.ContainsFunc(captionClasses, func(k string) bool { return markup.HasClass(c, k) })
	}); words != nil {
		pic.Caption = p.words(words)
	}
	p.parts = append(p.parts, article.Part{Picture: pic})
}

// fileName is the file a link to its page names: "/wiki/File:A_b.jpg" is
// "A b.jpg". Empty for any other link.
func fileName(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	_, name, ok := strings.Cut(u.Path, "/wiki/File:")
	if !ok {
		return ""
	}
	return canonical(name)
}

// canonical is a file's name as the API writes it.
func canonical(name string) string { return strings.TrimSpace(strings.ReplaceAll(name, "_", " ")) }

// words is what a reader sees of n, its white space collapsed: reference
// marks and the lists inside it left out, raised and lowered text and
// equations written in one line.
func (p *page) words(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		p.collect(&b, c)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// ordinals are the raised letters of 1st to 4th, which read as well plain.
var ordinals = []string{"st", "nd", "rd", "th"}

func (p *page) collect(b *strings.Builder, n *html.Node) {
	switch {
	case n.Type == html.TextNode:
		b.WriteString(n.Data)
		return
	case n.Type != html.ElementNode, skipped(n), isList(n):
		return
	case markup.HasClass(n, "sr-only"):
		// Read out by a browser only, bar the stroke of a fraction and the plus
		// between a whole number and one: 1 1/2, never 11/2.
		switch s := strings.TrimSpace(textOf(n)); s {
		case "/":
			b.WriteString(s)
		case "+":
			b.WriteByte(' ')
		}
		return
	case markup.HasClass(n, "mwe-math-element"):
		line := NoEquation
		math := markup.Find(n, func(c *html.Node) bool { return c.Data == "math" })
		if math == nil && n.Data == "math" {
			math = n
		}
		if math != nil {
			if s, ok := equation(math); ok {
				line = s
			}
		}
		if line == NoEquation {
			p.unwritten++
		}
		b.WriteString(line)
		return
	case n.DataAtom == atom.Br:
		b.WriteByte(' ')
	case n.DataAtom == atom.Sup:
		if s := p.words(n); slices.Contains(ordinals, s) {
			b.WriteString(s)
		} else {
			b.WriteString(raise(s))
		}
		return
	case n.DataAtom == atom.Sub:
		b.WriteString(lower(p.words(n)))
		return
	}
	block := n.DataAtom == atom.Div || n.DataAtom == atom.P
	if block {
		b.WriteByte(' ')
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		p.collect(b, c)
	}
	if block {
		b.WriteByte(' ')
	}
}

// dropEmptyHeadings takes out each heading with nothing under it: one
// followed by another of its own level or above, else by the end.
func (p *page) dropEmptyHeadings() {
	var out []article.Part
	next := 0 // the level of the heading kept last, going backwards; 0 for words
	ended := true
	for i := len(p.parts) - 1; i >= 0; i-- {
		level := p.levels[i]
		if level > 0 && (ended || next > 0 && next <= level) {
			continue
		}
		out = append(out, p.parts[i])
		next, ended = level, false
	}
	slices.Reverse(out)
	p.parts = out
}
