package story

import (
	"context"
	"errors"
	"image"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/domain/news"
)

// london reads every instant in a zone with daylight saving, as a user's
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

// fakeArticles answers every link with the same parts or error and records
// the link it was asked for.
type fakeArticles struct {
	parts []Part
	err   error
	asked *string
}

func (f fakeArticles) Article(_ context.Context, link string) ([]Part, error) {
	*f.asked = link
	return f.parts, f.err
}

// fakePictures answers each address with a picture one pixel wide per letter
// of its path, so a test can tell which landed where; "fail" in an address
// fails and "panic" panics. It counts the fetches.
type fakePictures struct {
	mu    *sync.Mutex
	asked *int
}

func newPictures() fakePictures { return fakePictures{mu: &sync.Mutex{}, asked: new(int)} }

var errRefused = errors.New("errRefused")

func (f fakePictures) Picture(_ context.Context, link string) (image.Image, error) {
	f.mu.Lock()
	*f.asked++
	f.mu.Unlock()
	switch {
	case strings.Contains(link, "fail"):
		return nil, errRefused
	case strings.Contains(link, "panic"):
		panic("bad picture")
	}
	return image.NewRGBA(image.Rect(0, 0, len(link), 1)), nil
}

func width(b Block) int {
	if b.Picture == nil {
		return 0
	}
	return b.Picture.Bounds().Dx()
}

func storyHeadline() news.Headline {
	return news.Headline{
		Title: "A story", Description: "The summary.", Published: publishedAt, Link: "https://example.com/story",
	}
}

func compose(t *testing.T, parts []Part) (View, fakePictures, error) {
	t.Helper()
	var asked string
	pics := newPictures()
	v, err := Compose(context.Background(), fakeArticles{parts: parts, asked: &asked}, pics, london(t), storyHeadline())
	if asked != storyHeadline().Link {
		t.Fatalf("asked for %q, want the headline's link", asked)
	}
	return v, pics, err
}

func TestComposeShowsTheArticle(t *testing.T) {
	t.Parallel()
	v, _, err := compose(t, []Part{{Text: "First."}, {Text: "Second."}})
	if err != nil {
		t.Fatal(err)
	}
	want := View{Title: "A story", Published: "09:00, Monday 21 December 2026", Body: []Block{{Text: "First."}, {Text: "Second."}}}
	if !reflect.DeepEqual(v, want) {
		t.Fatalf("view %+v, want %+v", v, want)
	}
}

// A live blog's update is headed by its time in the user's zone; July is
// British Summer Time, so a time left in UTC would read an hour early.
func TestAnUpdateIsHeadedByItsLocalTime(t *testing.T) {
	t.Parallel()
	summer := time.Date(2026, 7, 1, 8, 5, 0, 0, time.UTC)
	v, _, err := compose(t, []Part{
		{Text: "A titled update", Posted: summer},
		{Text: "Its words."},
		{Posted: summer.Add(time.Hour)},
		{Text: "Untitled words."},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Block{{Text: "09:05 · A titled update"}, {Text: "Its words."}, {Text: "10:05"}, {Text: "Untitled words."}}
	if !reflect.DeepEqual(v.Body, want) {
		t.Fatalf("body %+v, want %+v", v.Body, want)
	}
}

func TestComposeFetchesEachPictureInItsPlace(t *testing.T) {
	t.Parallel()
	ok, other := "https://example.com/a.png", "https://example.com/bb.png"
	v, _, err := compose(t, []Part{
		{Picture: ok, Caption: "Above"}, {Text: "Take a look at the image above."}, {Picture: other},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Body) != 3 || width(v.Body[0]) != len(ok) || v.Body[0].Caption != "Above" ||
		v.Body[1].Text == "" || width(v.Body[2]) != len(other) {
		t.Fatalf("body %+v", v.Body)
	}
}

func TestAPictureThatCannotBeHadKeepsItsCaption(t *testing.T) {
	t.Parallel()
	v, pics, err := compose(t, []Part{
		{Text: "Text."},
		{Picture: "https://example.com/fail.png", Caption: "Failed"},
		{Picture: "https://example.com/panic.png", Caption: "Panicked"},
		{Picture: "http://example.com/plain.png", Caption: "Not a web link"},
	})
	if !errors.Is(err, errRefused) || !strings.Contains(err.Error(), "bad picture") || !strings.Contains(err.Error(), storyHeadline().Link) {
		t.Errorf("error %v must name the story, the refusal and the panic", err)
	}
	if *pics.asked != 2 {
		t.Errorf("%d fetches, want 2: a link that is not https is never fetched", *pics.asked)
	}
	if v.Note != "" || len(v.Body) != 4 {
		t.Fatalf("view %+v", v)
	}
	for _, b := range v.Body[1:] {
		if b.Picture != nil || b.Caption == "" {
			t.Errorf("block %+v must keep its caption alone", b)
		}
	}
}

func TestComposeFetchesNoMoreThanMaxPictures(t *testing.T) {
	t.Parallel()
	parts := []Part{{Text: "Text."}}
	for range MaxPictures + 1 {
		parts = append(parts, Part{Picture: "https://example.com/p.png"})
	}
	v, pics, err := compose(t, parts)
	if err != nil || *pics.asked != MaxPictures || len(v.Body) != MaxPictures+1 {
		t.Fatalf("%d fetches, %d blocks, %v; want %d pictures", *pics.asked, len(v.Body), err, MaxPictures)
	}
}

func TestComposeFallsBackToTheSummary(t *testing.T) {
	t.Parallel()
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
		{"fetch fails", storyHeadline(), fakeArticles{err: errRefused}, NoFullText + reasonNoFetch, true},
		{"no text", storyHeadline(), fakeArticles{}, NoFullText + reasonNoText, false},
		{"pictures only", storyHeadline(), fakeArticles{parts: []Part{{Picture: "https://example.com/p.png"}}}, NoFullText + reasonNoText, false},
	}
	for _, c := range cases {
		var asked string
		c.src.asked = &asked
		v, err := Compose(context.Background(), c.src, newPictures(), london(t), c.h)
		if (err != nil) != c.wantErr || (c.wantErr && !errors.Is(err, errRefused)) {
			t.Errorf("%s: error %v", c.name, err)
		}
		if v.Note != c.note || !reflect.DeepEqual(v.Body, []Block{{Text: "The summary."}}) {
			t.Errorf("%s: note %q body %+v", c.name, v.Note, v.Body)
		}
	}
}

func TestWaitingShowsTheSummaryAndSaysSo(t *testing.T) {
	t.Parallel()
	v := Waiting(london(t), storyHeadline())
	if v.Note != Fetching || !reflect.DeepEqual(v.Body, []Block{{Text: "The summary."}}) {
		t.Fatalf("waiting view %+v", v)
	}
	// No description and no time: nothing invented for either.
	bare := Waiting(london(t), news.Headline{Title: "t"})
	if bare.Published != "" || bare.Body != nil {
		t.Fatalf("a bare headline gave %+v", bare)
	}
}

// A block's Size is the place it keeps on the page, whatever its picture's
// own; with neither it has none.
func TestABlocksPictureSize(t *testing.T) {
	t.Parallel()
	pic, place := image.NewRGBA(image.Rect(0, 0, 4, 3)), image.Pt(40, 30)
	for name, c := range map[string]struct {
		block Block
		want  image.Point
	}{
		"placed and here":    {Block{Picture: pic, Size: place}, place},
		"placed, on its way": {Block{Size: place}, place},
		"here":               {Block{Picture: pic}, image.Pt(4, 3)},
		"a paragraph":        {Block{Text: "Words."}, image.Point{}},
	} {
		if got := c.block.PictureSize(); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
