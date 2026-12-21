package story

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"remarkablepro-common/domain/news"
)

// london reads every instant in a zone with daylight saving, as an owner's
// tablet would.
func london(t *testing.T) Local {
	t.Helper()
	zone, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	return func(at time.Time) time.Time { return at.In(zone) }
}

var publishedAt = time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)

// fakeArticles answers every link with the same paragraphs or error and
// records the link it was asked for.
type fakeArticles struct {
	paragraphs []string
	err        error
	asked      *string
}

func (f fakeArticles) Article(_ context.Context, link string) ([]string, error) {
	*f.asked = link
	return f.paragraphs, f.err
}

func storyHeadline() news.Headline {
	return news.Headline{
		Title: "A story", Description: "The summary.", Published: publishedAt, Link: "https://example.com/story",
	}
}

func TestComposeShowsTheArticle(t *testing.T) {
	t.Parallel()
	var asked string
	src := fakeArticles{paragraphs: []string{"First.", "Second."}, asked: &asked}
	v, err := Compose(context.Background(), src, london(t), storyHeadline())
	if err != nil {
		t.Fatal(err)
	}
	want := View{Title: "A story", Published: "09:00, Monday 21 December 2026", Paragraphs: []string{"First.", "Second."}}
	if !reflect.DeepEqual(v, want) || asked != storyHeadline().Link {
		t.Fatalf("view %+v asked %q, want %+v asked the headline's link", v, asked, want)
	}
}

func TestComposeFallsBackToTheSummary(t *testing.T) {
	t.Parallel()
	failure := errors.New("refused")
	noLink := storyHeadline()
	noLink.Link = "http://example.com/story"
	cases := []struct {
		name    string
		h       news.Headline
		src     fakeArticles
		note    string
		wantErr bool
	}{
		{"no web link", noLink, fakeArticles{}, NoFullText + reasonNoLink, false},
		{"fetch fails", storyHeadline(), fakeArticles{err: failure}, NoFullText + reasonNoFetch, true},
		{"no text", storyHeadline(), fakeArticles{}, NoFullText + reasonNoText, false},
	}
	for _, c := range cases {
		var asked string
		c.src.asked = &asked
		v, err := Compose(context.Background(), c.src, london(t), c.h)
		if (err != nil) != c.wantErr || (c.wantErr && !errors.Is(err, failure)) {
			t.Errorf("%s: error %v", c.name, err)
		}
		if v.Note != c.note || !reflect.DeepEqual(v.Paragraphs, []string{"The summary."}) {
			t.Errorf("%s: note %q paragraphs %q", c.name, v.Note, v.Paragraphs)
		}
	}
}

func TestWaitingShowsTheSummaryAndSaysSo(t *testing.T) {
	t.Parallel()
	v := Waiting(london(t), storyHeadline())
	if v.Note != Fetching || !reflect.DeepEqual(v.Paragraphs, []string{"The summary."}) {
		t.Fatalf("waiting view %+v", v)
	}
	// No description and no time: nothing invented for either.
	bare := Waiting(london(t), news.Headline{Title: "t"})
	if bare.Published != "" || bare.Paragraphs != nil {
		t.Fatalf("a bare headline gave %+v", bare)
	}
}
