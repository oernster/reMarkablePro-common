package article

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// markedPage has the block shape measured on BBC article pages, with sample
// text in place of a real story.
const markedPage = `<html><body><nav><p>Menu</p></nav><article>
<div data-block="headline"><h1>Sample headline</h1></div>
<div data-block="image"><figure><p>Image source, Someone</p></figure></div>
<div data-block="text"><div><p>First   paragraph with a <a href="/x">link</a>, then more.</p>
<p>Second<br>line.</p><p> </p></div></div>
<div data-block="subheadline"><h2>A subheading</h2></div>
<div data-block="text"><p>Third paragraph.</p></div>
<div data-block="links"><p>Another story</p></div>
</article><p>Footer</p></body></html>`

const plainPage = `<html><body><article><h1>Title</h1>
<p>Opening.</p><figure><img src="a.jpg"><figcaption><p>Caption</p></figcaption></figure>
<aside><p>Related</p></aside><section><p>Closing.</p></section></article></body></html>`

func TestParagraphsFollowsTheMarkedBlocks(t *testing.T) {
	t.Parallel()
	got, err := Paragraphs(strings.NewReader(markedPage))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"First paragraph with a link, then more.", "Second line.", "A subheading", "Third paragraph."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paragraphs %q, want %q", got, want)
	}
}

func TestParagraphsFallsBackToTheArticlesParagraphs(t *testing.T) {
	t.Parallel()
	got, err := Paragraphs(strings.NewReader(plainPage))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Opening.", "Closing."}; !reflect.DeepEqual(got, want) {
		t.Fatalf("paragraphs %q, want %q", got, want)
	}
}

func TestParagraphsWithoutAnArticleIsNone(t *testing.T) {
	t.Parallel()
	for _, page := range []string{"<html><body><p>Loose text</p></body></html>", "<article><h1>Video only</h1></article>"} {
		got, err := Paragraphs(strings.NewReader(page))
		if err != nil || len(got) != 0 {
			t.Errorf("%q gave %q, %v", page, got, err)
		}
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
	got, err := reader.Article(context.Background(), srv.URL+"/story")
	if err != nil || len(got) != 2 {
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
