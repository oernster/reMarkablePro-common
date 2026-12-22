package wikipedia

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"remarkablepro-common/infrastructure/markup"

	"remarkablepro-common/domain/article"
)

// shown writes parts in short: a heading behind "# ", a picture as its name
// and caption in square brackets.
func shown(parts []article.Part) []string {
	var out []string
	for _, p := range parts {
		switch {
		case p.Heading:
			out = append(out, "# "+p.Text)
		case p.Picture.Name != "":
			out = append(out, "["+p.Picture.Name+": "+p.Picture.Caption+"]")
		default:
			out = append(out, p.Text)
		}
	}
	return out
}

func reads(t *testing.T, source string, want ...string) page {
	t.Helper()
	p := parse(source)
	if got := shown(p.parts); !slices.Equal(got, want) {
		t.Errorf("read\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	return p
}

// A page holding each of the parts left out shows none of them.
func TestThePartsLeftOut(t *testing.T) {
	t.Parallel()
	reads(t, `<div class="mw-content-ltr mw-parser-output"><div class="shortdescription noprint">Short</div>
<div role="note" class="hatnote navigation-not-searchable">For others, see others.</div><style>p{}</style>
<table class="infobox"><tr><td><p>Boxed</p></td></tr></table>
<p class="mw-empty-elt"></p>
<p>A <b>sample</b> device<sup id="r1" class="reference"><a href="#n1"><span class="cite-bracket">[</span>1]</a></sup> measures<sup class="noprint Inline-Template">[<i>citation needed</i>]</sup>.
<span style="display: none">Hidden</span><span id="coordinates">51N</span></p>
<div class="mw-heading mw-heading2"><h2 id="Use">Use<span class="mw-editsection">[edit]</span></h2></div><p>It is used.</p><p>.</p>
<div class="mw-heading mw-heading2"><h2>Empty</h2></div><div class="mw-heading mw-heading3"><h3>Emptier</h3></div>
<div class="mw-heading mw-heading2"><h2>Kept</h2></div><div class="mw-heading mw-heading3"><h3>Inner</h3></div><p>Words.</p>
<div class="mw-heading mw-heading2"><h2>See also</h2></div><ul><li>Other</li></ul>
<div class="mw-heading mw-heading3"><h3>Books</h3></div><p>A book.</p><figure><a href="/wiki/File:Late.jpg" class="mw-file-description"></a></figure>
<div class="mw-heading mw-heading2"><h2>Legacy</h2></div><p>It lasted.</p>
<div class="mw-heading mw-heading2"><h2>References</h2></div><ol class="references"><li>One</li></ol><div><p>Two</p></div>
<div class="navbox"><p>More</p></div></div>`,
		"A sample device measures.", "# Use", "It is used.", "# Kept", "# Inner", "Words.", "# Legacy", "It lasted.")
}

// Lists, quotations and definitions are read in order, a list inside an entry
// after it.
func TestListsAndQuotations(t *testing.T) {
	t.Parallel()
	reads(t, `<p>Kinds:</p><ul><li>One<ul><li>Inner</li></ul></li><li>Two</li></ul>
<blockquote><p>Quoted.</p></blockquote><blockquote>Bare<br>quote.</blockquote><dl><dt>Term</dt><dd>Meaning</dd></dl>`,
		"Kinds:", "• One", "• Inner", "• Two", "Quoted.", "Bare quote.", "Term", "Meaning")
}

// Pictures of each form come with their captions; one with no page
// of its own is left out.
func TestPicturesAndTheirCaptions(t *testing.T) {
	t.Parallel()
	reads(t, `<figure typeof="mw:File/Thumb"><a href="/wiki/File:Crab_Nebula%2C_M1.jpg" class="mw-file-description"><img></a><figcaption>The <i>nebula</i><sup class="reference">[2]</sup></figcaption></figure>
<ul class="gallery"><li class="gallerybox"><div class="thumb"><a href="/wiki/File:A.png" class="mw-file-description"><img></a></div><div class="gallerytext">First</div></li></ul>
<div class="thumb tmulti"><div class="thumbinner"><div class="tsingle"><a href="/wiki/File:B.png" class="mw-file-description"></a><div class="thumbcaption">Second</div></div><div class="tsingle"><a href="/wiki/File:C.png" class="mw-file-description"></a></div></div></div>
<div class="thumb tnone"><a href="/wiki/File:D.png" class="mw-file-description"></a><div class="thumbcaption">Third</div></div>
<figure><video></video></figure><figure><a href="https://example.com/x" class="mw-file-description"></a></figure><figure><a href="%zz" class="mw-file-description"></a></figure>`,
		"[Crab Nebula, M1.jpg: The nebula]", "[A.png: First]", "[B.png: Second]", "[C.png: ]", "[D.png: Third]")
}

// Raised and lowered text and fractions read on one line.
func TestRaisedAndLoweredText(t *testing.T) {
	t.Parallel()
	reads(t, `<p>10<sup>−4</sup> m<sup>2</sup>, x<sup>a</sup>, y<sup>ab</sup>, the 19<sup>th</sup>, H<sub>2</sub>O, T<sub>max</sub>, z<sup> </sup>,
<span class="frac"><span class="num">1</span>⁄<span class="den">2</span></span>, <span class="sfrac"><span class="num">3</span><span class="sr-only">/</span><span class="den">4</span></span><span class="sr-only">read out</span>,
<span class="frac">1<span class="sr-only">+</span><span class="num">1</span>⁄<span class="den">2</span></span></p>`,
		"10⁻⁴ m², x^a, y^(ab), the 19th, H₂O, T_(max), z, 1⁄2, 3/4, 1 1⁄2")
}

func math(t *testing.T, inner string) (string, bool) {
	t.Helper()
	doc, err := html.Parse(strings.NewReader("<math><semantics>" + inner + `<annotation encoding="application/x-tex">\tex</annotation></semantics></math>`))
	if err != nil {
		t.Fatal(err)
	}
	return equation(markup.Find(doc, func(n *html.Node) bool { return n.Data == "math" }))
}

// Equations on one line.
func TestEquationsReadOnOneLine(t *testing.T) {
	t.Parallel()
	for want, inner := range map[string]string{
		"Δφ = 2πΔL/λ":        `<mrow><mi mathvariant="normal">Δ</mi><mi>φ</mi><mo>=</mo><mfrac><mrow><mn>2</mn><mi>π</mi><mi>Δ</mi><mi>L</mi></mrow><mi>λ</mi></mfrac></mrow>`,
		"E = mc²":            `<mi>E</mi><mo>=</mo><mi>m</mi><msup><mi>c</mi><mn>2</mn></msup>`,
		"x₁² + y^k":          `<msubsup><mi>x</mi><mn>1</mn><mn>2</mn></msubsup><mo>+</mo><msup><mi>y</mi><mi>k</mi></msup>`,
		"f(−a, b) = −1":      `<mi>f</mi><mo>(</mo><mo>−</mo><mi>a</mi><mo>,</mo><mi>b</mi><mo>)</mo><mo>=</mo><mo>−</mo><mn>1</mn>`,
		"(a + b)/(c/d)":      `<mfrac><mrow><mi>a</mi><mo>+</mo><mi>b</mi></mrow><mfrac><mi>c</mi><mi>d</mi></mfrac></mfrac>`,
		"√(1 − v²) sin θ":    `<msqrt><mn>1</mn><mo>−</mo><msup><mi>v</mi><mn>2</mn></msup></msqrt><mo>&#x2062;</mo><mi>sin</mi><mspace></mspace><mi>θ</mi>`,
		"(a + b)² (a + b)³x": `<mrow><msup><mrow><mi>a</mi><mo>+</mo><mi>b</mi></mrow><mn>2</mn></msup></mrow><mspace></mspace><msup><mrow><mo>(</mo><mi>a</mi><mo>+</mo><mi>b</mi><mo>)</mo></mrow><mn>3</mn></msup><mi>x</mi>`,
		"v_e mod 3":          `<msub><mi>v</mi><mi>e</mi></msub><mo>mod</mo><mn>3</mn>`,
	} {
		if got, ok := math(t, inner); !ok || got != want {
			t.Errorf("wrote %q, %v; want %q", got, ok, want)
		}
	}
}

// An equation with a part that has no line form gives its stand-in,
// counted; the words round it are whole.
func TestAnEquationThatCannotBeWritten(t *testing.T) {
	t.Parallel()
	for _, inner := range []string{`<mtable><mtr><mtd><mn>1</mn></mtd></mtr></mtable>`, `<mfrac><mn>1</mn></mfrac>`, ``} {
		if got, ok := math(t, inner); ok {
			t.Errorf("%s was written %q", inner, got)
		}
	}
	p := reads(t, `<p>Where <span class="mwe-math-element"><span><math><mover><mi>x</mi><mo>^</mo></mover></math></span><img></span> is big,
<span class="mwe-math-element"><img></span> small and <span class="mwe-math-element"><math><mi>n</mi></math></span> or <math class="mwe-math-element"><mi>m</mi></math> whole.</p>`,
		"Where [equation] is big, [equation] small and n or m whole.")
	if p.unwritten != 2 {
		t.Errorf("%d equations counted as unwritten", p.unwritten)
	}
}
