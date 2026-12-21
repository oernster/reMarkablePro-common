package feeds

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/testkit"
)

// A synthetic document with the structure observed in the live BBC feed on
// 2026-12-21; no real headline text is stored here.
const bbcDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss xmlns:media="http://search.yahoo.com/mrss/" version="2.0"><channel><title><![CDATA[BBC News]]></title>
<item><title><![CDATA[First sample headline]]></title><description><![CDATA[First description.]]></description>
<link>https://example.com/a</link><guid isPermaLink="false">https://example.com/a#1</guid>
<pubDate>Sun, 20 Dec 2026 22:19:15 GMT</pubDate><media:thumbnail width="240" height="135" url="https://example.com/a.jpg"/></item>
<item><title><![CDATA[  ]]></title><description>untitled items are skipped</description></item>
<item><title>Second sample headline</title><description>Second.</description><pubDate>not a date</pubDate></item>
</channel></rss>`

func TestNewsHeadlines(t *testing.T) {
	t.Parallel()
	srv, _ := testkit.Serve(t, http.StatusOK, bbcDoc)
	hs, err := NewNews(srv.Client()).Headlines(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Headlines: %v", err)
	}
	if len(hs) != 2 || hs[0].Title != "First sample headline" || hs[0].Description != "First description." || hs[0].Link != "https://example.com/a" {
		t.Fatalf("headlines %+v", hs)
	}
	if got := hs[0].Published.Format("2006-01-02 15:04:05"); got != "2026-12-20 22:19:15" {
		t.Errorf("published %s", got)
	}
	if !hs[1].Published.IsZero() {
		t.Errorf("unreadable date must be zero, got %v", hs[1].Published)
	}
}

// A synthetic item with the description shape observed in the Guardian's
// feeds on 2026-12-21: paragraphs, a list of links and a closing link to the
// item itself.
const guardianDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><item><title>A sample live blog</title>
<link>https://example.com/live</link>
<description>&lt;p&gt;The summary.&lt;/p&gt;&lt;ul&gt;&lt;li&gt;&lt;a href="https://example.com/other"&gt;Another story&lt;/a&gt;&lt;/li&gt;&lt;/ul&gt; &lt;a href="https://example.com/live"&gt;Continue reading...&lt;/a&gt;</description>
</item></channel></rss>`

func TestADescriptionIsReadAsHTML(t *testing.T) {
	t.Parallel()
	srv, _ := testkit.Serve(t, http.StatusOK, guardianDoc)
	hs, err := NewNews(srv.Client()).Headlines(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Headlines: %v", err)
	}
	if want := "The summary. Another story"; len(hs) != 1 || hs[0].Description != want {
		t.Fatalf("headlines %+v, want the description %q", hs, want)
	}
}

func TestFetchKeepsEveryItemInOrder(t *testing.T) {
	t.Parallel()
	srv, asked := testkit.Serve(t, http.StatusOK, bbcDoc)
	items, err := Fetch(context.Background(), srv.Client(), srv.URL+"/feed")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[2].Title != "Second sample headline" || asked.Path != "/feed" {
		t.Fatalf("items %+v asked %q", items, asked.Path)
	}
}

func TestParseDateAcceptsNumericZone(t *testing.T) {
	t.Parallel()
	if got := parseDate("Mon, 21 Dec 2026 10:00:00 +0100").Format("15:04"); got != "09:00" {
		t.Errorf("got %s", got)
	}
}

func TestFeedFailures(t *testing.T) {
	t.Parallel()
	notFound, _ := testkit.Serve(t, http.StatusNotFound, "")
	if _, err := NewNews(notFound.Client()).Headlines(context.Background(), notFound.URL); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("404 err = %v", err)
	}
	html, _ := testkit.Serve(t, http.StatusOK, "<html><body>not a feed</body></html>")
	if _, err := NewNews(html.Client()).Headlines(context.Background(), html.URL); !errors.Is(err, ErrMalformed) {
		t.Errorf("html err = %v", err)
	}
	if _, err := NewNews(http.DefaultClient).Headlines(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Error("unreachable server not reported")
	}
	if _, err := NewNews(http.DefaultClient).Headlines(context.Background(), "::bad"); err == nil {
		t.Error("bad URL not reported")
	}
}

// A synthetic document with each picture form measured on 2026-12-21: sizes
// in media:content (the Guardian), a thumbnail (the BBC), a video named the
// same way and the full HTML in content:encoded (NASA).
const mediaDoc = `<?xml version="1.0"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/" xmlns:content="http://purl.org/rss/1.0/modules/content/">
<channel><title>  Sample paper  </title>
<item><title>Sized</title><link>https://example.com/s</link>
<media:content width="140" url="https://example.com/140.jpg"/><media:content width="wide" url="https://example.com/x.jpg"/>
<media:content medium="video" url="https://example.com/v.mp4"/><media:thumbnail width="240" url="https://example.com/t.jpg"/>
<content:encoded><![CDATA[<p><img src="https://example.com/n.jpg"></p>]]></content:encoded></item>
</channel></rss>`

func TestAChannelGivesItsTitleAndEachItemsPictures(t *testing.T) {
	t.Parallel()
	srv, _ := testkit.Serve(t, http.StatusOK, mediaDoc)
	ch, err := FetchChannel(context.Background(), srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Title != "Sample paper" || len(ch.Items) != 1 {
		t.Fatalf("channel %+v", ch)
	}
	it := ch.Items[0]
	if len(it.Contents) != 3 || it.Contents[0].Width != "140" || it.Contents[1].Width != "wide" || len(it.Thumbnails) != 1 || it.Thumbnails[0].URL != "https://example.com/t.jpg" {
		t.Fatalf("media %+v %+v", it.Contents, it.Thumbnails)
	}
	if !it.Contents[0].IsImage() || it.Contents[2].IsImage() || (Media{Type: "audio/mpeg"}).IsImage() || !(Media{Medium: "image", Type: "image/jpeg"}).IsImage() {
		t.Fatal("pictures and other media are not told apart")
	}
	if !strings.Contains(it.Encoded, "n.jpg") {
		t.Fatalf("encoded %q", it.Encoded)
	}
}

// A settings file's feeds read back as the feeds written, in order.
func TestAListedFeedReadsBackAsWritten(t *testing.T) {
	t.Parallel()
	want := []news.Feed{{Name: "One", URL: "https://example.com/1"}, {Name: "Two", URL: "https://example.com/2"}}
	entries := []Entry{EntryOf(want[0]), EntryOf(want[1])}
	if got := Listed(entries); !reflect.DeepEqual(got, want) {
		t.Errorf("read back %+v", got)
	}
}
