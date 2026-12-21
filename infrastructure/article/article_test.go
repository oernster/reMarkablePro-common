package article

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"remarkablepro-common/application/story"
)

// markedPage has the block shape measured on BBC article pages, with sample
// text and example.com addresses in place of a real story.
const markedPage = `<html><body><nav><p>Menu</p></nav><article>
<div data-block="headline"><h1>Sample headline</h1></div>
<div data-block="image"><figure><div><span><picture>
<img alt="What the picture shows" src="https://example.com/pic/1024.png"
 srcset="https://example.com/pic/240.png 240w, https://example.com/pic/976.png 976w, https://example.com/pic/480.png 480w">
</picture></span></div><figcaption><span class="visually-hidden sample">Image caption, </span><p>A sample caption.</p></figcaption></figure></div>
<div data-block="text"><div><p>First   paragraph with a <a href="/x">link</a>, then more.</p>
<p>Second<br>line.</p><p> </p></div></div>
<div data-block="image"><figure><p>Image source, Someone</p></figure></div>
<div data-block="subheadline"><h2>A subheading</h2></div>
<div data-block="image"><figure><img src="/pic/plain.jpg"></figure></div>
<div data-block="text"><p>Third <span class="visually-hidden">unseen </span>paragraph.</p></div>
<div data-block="links"><p>Another story</p></div>
</article><p>Footer</p></body></html>`

const plainPage = `<html><body><article><h1>Title</h1>
<p>Opening.</p><figure><img src="a.jpg"><figcaption><p>Caption</p></figcaption></figure>
<figure><blockquote>A quote, no picture</blockquote></figure>
<aside><p>Related</p></aside><section><p>Closing.</p></section></article></body></html>`

// wordpressPage has the block shape measured on New Scientist pages, with
// sample text and example.com addresses in place of a real story.
const wordpressPage = `<html><body><article>
<section class="article__header"><header><p class="article__category">Physics</p><h1>Sample headline</h1></header></section>
<figure class="wp-block-image"><img src="https://example.com/pic/lead.jpg?crop=1&amp;resize=2"><figcaption class="wp-element-caption"><div class="wp-image__caption--text">A sample caption</div><div class="wp-image__caption--credit">Someone/Agency</div></figcaption></figure>
<div class="article__content"><p class="wp-block-paragraph">First paragraph.</p>
<div class="advert-wrapper"><div class="advert"><p class="advert__copy">Advertisement</p></div></div>
<p class="is-style-default wp-block-paragraph">Second paragraph.</p>
<div class="read-more__standard wp-block-newscientist-read-more"><a href="/other"><p>Another story</p></a></div>
<h2 class="wp-block-heading">A subheading</h2>
<figure class="wp-block-embed is-type-rich"><div class="wp-block-embed__wrapper"><iframe src="https://example.com/chart"></iframe></div></figure>
<p class="wp-block-paragraph">Third paragraph.</p>
<div class="journal-reference__wrapper wp-block-newscientist-read-more"><p>Sample Journal DOI: 10.0000/sample</p></div></div>
<div class="article__footer"><section class="author-cards"><div class="author-card__bio"><p>A writer who covers samples,&hellip;</p></div></section></div>
</article></body></html>`

// storytextPage has the shape measured on NPR pages, with sample text and
// example.com addresses in place of a real story.
const storytextPage = `<html><body><article class="story">
<div class="story-meta"><div class="byline-container--block"><p class="byline__name--block">By</p><div class="byline"><div class="byline__photo"><img src="/face.jpg"></div><p class="byline__name">A Reporter</p></div></div></div>
<div class="storytext storylocation linkLocation">
<div class="bucketwrap image large"><div class="imagewrap"><picture><source srcset="https://example.com/pic/400.webp 400w" type="image/webp"><img class="img" src="https://example.com/pic/1100.webp"></picture></div>
<div class="credit-caption"><div class="caption-wrap"><div class="caption"><p>A sample caption. <b class="credit">Someone/AP</b><b class="hide-caption"><b>hide caption</b></b></p></div><button class="toggle-caption"><b>toggle caption</b></button></div><span class="credit">Someone/AP</span></div></div>
<p>First paragraph.</p>
<div class="bucketwrap internallink insettwocolumn"><div class="bucket img"><a class="imagewrap"><img src="/other.webp"></a><p>Another story</p></div></div>
<aside class="ad-wrap backstage"><p>Sponsor Message</p></aside>
<h3 class="edTag">A subheading</h3>
<p>Second paragraph.</p></div>
<div class="transcript storytext"><p></p><p>HOST: A question?</p><p class="disclaimer">Copyright sample. All rights reserved.</p></div>
<div class="anti-fraud-message"><p>A funding notice.</p></div>
</article></body></html>`

// guardianPage has the shape measured on Guardian article pages, with sample
// text and example.com addresses in place of a real story.
const guardianPage = `<html><body><article>
<div data-gu-name="media"><figure><picture><img src="https://example.com/pic/lead.jpg"></picture><figcaption>A lead caption</figcaption></figure></div>
<div data-gu-name="standfirst"><div><p>The summary under the headline.</p><ul><li><p><a href="/live">Sample live: latest updates</a></p></li></ul></div></div>
<div data-gu-name="body"><p>First paragraph.</p>
<blockquote><p><svg><title>double quotation mark</title><path d="M0 0"></path></svg>A quoted line.</p></blockquote>
<figure><gu-island><div><aside><div><img src="https://example.com/pic/related.jpg"></div><p>Another story</p></aside></div></gu-island></figure>
<figure><gu-island><div data-component="rich-link"><a><img src="https://example.com/pic/card.jpg"><div>Another story</div></a></div></gu-island></figure>
<p>Second paragraph.</p></div>
</article></body></html>`

// livePage has the live blog shape measured on Guardian pages: a pinned copy
// of the opening update first, then the updates newest first, each its own
// <article> with its time and any title in its header.
const livePage = `<html><body><main>
<article class="block"><header><span>02.22 EST</span><h2>Introduction: a sample day</h2></header><p>Good morning.</p></article>
<article class="block"><header><a><time datetime="2026-12-21T10:13:10.000Z">10m ago</time><span>05.13 EST</span></a><h2>A titled update</h2><div><img src="/face.jpg"><span>A Reporter</span></div></header>
<p>Its first paragraph.</p><figure><img src="https://example.com/pic/update.jpg"><figcaption>An update caption</figcaption></figure></article>
<article class="block"><header><time datetime="2026-12-21T09:29:12.000Z">52m ago</time></header><p>An untitled update.</p></article>
<article class="block"><header><time datetime="not a time">later</time></header><p>A time that cannot be read.</p></article>
<article class="block"><p>No header at all.</p></article>
<article class="block"><header><time datetime="2026-12-21T07:22:00.000Z">3h ago</time><span>02.22 EST</span><h2>Introduction: a sample day</h2></header><p>Good morning.</p></article>
</main></body></html>`

// page is where the sample pages are said to live, for relative addresses.
var page, _ = url.Parse("https://example.com/news/story")

func TestPartsFollowTheMarkedBlocks(t *testing.T) {
	t.Parallel()
	got, err := Parts(strings.NewReader(markedPage), page)
	if err != nil {
		t.Fatal(err)
	}
	want := []story.Part{
		{Picture: "https://example.com/pic/976.png", Caption: "A sample caption."},
		{Text: "First paragraph with a link, then more."},
		{Text: "Second line."},
		{Text: "A subheading"},
		{Picture: "https://example.com/pic/plain.jpg"},
		{Text: "Third paragraph."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts\n%q\nwant\n%q", got, want)
	}
}

func TestPartsFollowTheWordPressBlocks(t *testing.T) {
	t.Parallel()
	got, err := Parts(strings.NewReader(wordpressPage), page)
	if err != nil {
		t.Fatal(err)
	}
	want := []story.Part{
		{Picture: "https://example.com/pic/lead.jpg?crop=1&resize=2", Caption: "A sample caption Someone/Agency"},
		{Text: "First paragraph."},
		{Text: "Second paragraph."},
		{Text: "A subheading"},
		{Text: "Third paragraph."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts\n%q\nwant\n%q", got, want)
	}
}

func TestPartsFollowTheStorytext(t *testing.T) {
	t.Parallel()
	got, err := Parts(strings.NewReader(storytextPage), page)
	if err != nil {
		t.Fatal(err)
	}
	want := []story.Part{
		{Picture: "https://example.com/pic/1100.webp", Caption: "A sample caption. Someone/AP"},
		{Text: "First paragraph."},
		{Text: "A subheading"},
		{Text: "Second paragraph."},
		{Text: "HOST: A question?"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts\n%q\nwant\n%q", got, want)
	}
}

func TestGuardianPagesLeaveOutIconsLinksAndOtherStoriesPictures(t *testing.T) {
	t.Parallel()
	got, err := Parts(strings.NewReader(guardianPage), page)
	if err != nil {
		t.Fatal(err)
	}
	want := []story.Part{
		{Picture: "https://example.com/pic/lead.jpg", Caption: "A lead caption"},
		{Text: "The summary under the headline."},
		{Text: "First paragraph."},
		{Text: "A quoted line."},
		{Text: "Second paragraph."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts\n%q\nwant\n%q", got, want)
	}
}

func TestALiveBlogGivesEveryUpdateOnceWithItsTime(t *testing.T) {
	t.Parallel()
	got, err := Parts(strings.NewReader(livePage), page)
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) time.Time {
		t.Helper()
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	want := []story.Part{
		{Text: "A titled update", Posted: at("2026-12-21T10:13:10Z")},
		{Text: "Its first paragraph."},
		{Picture: "https://example.com/pic/update.jpg", Caption: "An update caption"},
		{Posted: at("2026-12-21T09:29:12Z")},
		{Text: "An untitled update."},
		{Text: "A time that cannot be read."},
		{Text: "No header at all."},
		{Text: "Introduction: a sample day", Posted: at("2026-12-21T07:22:00Z")},
		{Text: "Good morning."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts\n%+v\nwant\n%+v", got, want)
	}
}

// The measured NPR pages put every block straight under storytext; a
// wrapper with no mark of its own is looked into rather than dropped.
func TestStorytextLooksIntoAWrapper(t *testing.T) {
	t.Parallel()
	doc := `<article><div class="storytext"><div><p>Wrapped.</p></div></div></article>`
	got, err := Parts(strings.NewReader(doc), page)
	if err != nil || !reflect.DeepEqual(got, []story.Part{{Text: "Wrapped."}}) {
		t.Fatalf("parts %q, %v", got, err)
	}
}

// A paragraph whose words are all links, separators aside, is the page's
// navigation (the Evening Standard's "News | UK" above its headline, measured
// 2026-12-21); a paragraph with a link inside its own words is the story's.
func TestAParagraphOfLinksAloneIsLeftOut(t *testing.T) {
	t.Parallel()
	doc := `<article><p><a href="/news">News</a> | <a href="/news/uk">UK</a></p>` +
		`<h1>Sample headline</h1><p>The story, with <a href="/x">a link</a> in it.</p>` +
		`<p><a href="/more">Read more</a></p></article>`
	got, err := Parts(strings.NewReader(doc), page)
	if want := []story.Part{{Text: "The story, with a link in it."}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("parts %q, %v; want %q", got, err, want)
	}
}

func TestPartsFallBackToTheArticlesParagraphsAndFigures(t *testing.T) {
	t.Parallel()
	got, err := Parts(strings.NewReader(plainPage), page)
	if err != nil {
		t.Fatal(err)
	}
	want := []story.Part{
		{Text: "Opening."},
		{Picture: "https://example.com/news/a.jpg", Caption: "Caption"},
		{Text: "Closing."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts %q, want %q", got, want)
	}
}

func TestAPictureWithoutAUsableAddressIsLeftOut(t *testing.T) {
	t.Parallel()
	for _, img := range []string{`<img>`, `<img src="http://[::1">`, `<img srcset="  ">`} {
		doc := `<article><p>Text.</p><figure>` + img + `<figcaption>Lost</figcaption></figure></article>`
		got, err := Parts(strings.NewReader(doc), page)
		if err != nil || !reflect.DeepEqual(got, []story.Part{{Text: "Text."}}) {
			t.Errorf("%s gave %q, %v", img, got, err)
		}
	}
}

func TestPartsWithoutAnArticleIsNone(t *testing.T) {
	t.Parallel()
	for _, doc := range []string{"<html><body><p>Loose text</p></body></html>", "<article><h1>Video only</h1></article>"} {
		got, err := Parts(strings.NewReader(doc), page)
		if err != nil || len(got) != 0 {
			t.Errorf("%q gave %q, %v", doc, got, err)
		}
	}
}

func TestAPageThatCannotBeReadIsAnError(t *testing.T) {
	t.Parallel()
	if _, err := Parts(iotest.ErrReader(errors.New("cut off")), page); err == nil {
		t.Error("a failed read gave no error")
	}
}

func TestArticleFetchesAndReads(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(plainPage))
	}))
	t.Cleanup(srv.Close)
	reader := New(srv.Client())
	got, err := reader.Article(context.Background(), srv.URL+"/news/story")
	if err != nil || len(got) != 3 || got[1].Picture != srv.URL+"/news/a.jpg" {
		t.Fatalf("story gave %q, %v", got, err)
	}
	if _, err := reader.Article(context.Background(), srv.URL+"/missing"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("404 err = %v", err)
	}
	if _, err := reader.Article(context.Background(), "::bad"); err == nil {
		t.Error("bad link not reported")
	}
	if _, err := New(http.DefaultClient).Article(context.Background(), "http://127.0.0.1:1/"); err == nil {
		t.Error("unreachable server not reported")
	}
}
