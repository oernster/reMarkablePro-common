package markup

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func parse(t *testing.T, s string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestTextReadsWhatAReaderSees(t *testing.T) {
	t.Parallel()
	doc := parse(t, `<div><p>First  <a href="/x">link</a>, then<br>more.</p>`+
		`<div>Caption</div><div>Credit</div><ul><li>One</li><li>Two</li></ul>`+
		`<p><span class="visually-hidden other">Unseen </span><b class="hide-caption">hide caption</b>`+
		`<svg><title>double quotation mark</title></svg>Quoted.<script>var x;</script><style>p{}</style></p></div>`)
	want := "First link, then more. Caption Credit One Two Quoted."
	if got := Text(doc); got != want {
		t.Fatalf("text %q, want %q", got, want)
	}
}

func TestFindAndAttrAndHasClass(t *testing.T) {
	t.Parallel()
	doc := parse(t, `<div><p class="a b" id="first">x</p><p id="second">y</p></div>`)
	p := Find(doc, func(n *html.Node) bool { return n.DataAtom == atom.P })
	if p == nil || Attr(p, "id") != "first" || Attr(p, "lang") != "" {
		t.Fatalf("found %v", p)
	}
	if !HasClass(p, "b") || HasClass(p, "c") {
		t.Error("classes misread")
	}
	if Find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Table }) != nil {
		t.Error("found an element that is not there")
	}
}

// The description shapes measured on 2026-12-21: the Guardian's paragraphs,
// lists and links ending in a link to the item itself; the Independent's
// paragraphs; NASA's plain text holding character references; the BBC's
// plain text.
func TestFragmentReadsAFeedDescription(t *testing.T) {
	t.Parallel()
	const self = "https://example.com/news/story"
	for _, c := range []struct{ name, in, want string }{
		{"guardian", `<p>A summary.</p><ul><li><p><a href="https://example.com/other">Another story</a></p></li></ul>` +
			`<p><strong>Bold</strong> words.</p> <a href=" ` + self + ` ">Continue reading...</a>`,
			"A summary. Another story Bold words."},
		{"independent", `<p>One sentence.</p><p>Another.</p>`, "One sentence. Another."},
		{"references", `Today&#8217;s sky &amp; more`, "Today’s sky & more"},
		{"plain", "  A plain   summary. ", "A plain summary."},
		{"no own link known", `<p>Text <a href="` + self + `">link</a></p>`, "Text link"},
	} {
		own := self
		if c.name == "no own link known" {
			own = ""
		}
		if got := Fragment(c.in, own); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
