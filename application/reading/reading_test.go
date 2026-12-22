package reading

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/article"
)

var errDown = errors.New("down")

type logLines struct{ lines []string }

func (l *logLines) Printf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logLines) want(t *testing.T, parts ...string) {
	t.Helper()
	if len(l.lines) != len(parts) {
		t.Fatalf("log %q, want %d lines", l.lines, len(parts))
	}
	for i, p := range parts {
		if !strings.Contains(l.lines[i], p) {
			t.Errorf("line %q does not say %q", l.lines[i], p)
		}
	}
}

// desk is a source, a library and an album in memory.
type desk struct {
	articles map[string]article.Article
	pictures map[string]bool
	errs     map[string]error
	saveErr  error
	asked    []string
}

func newDesk() *desk {
	return &desk{articles: map[string]article.Article{}, pictures: map[string]bool{}, errs: map[string]error{}}
}

func sample(title string) article.Article {
	return article.Article{Topic: article.Topic{Title: title}, Name: title,
		Main:  article.Picture{Name: title + ".jpg", Link: title + " 1", Licence: "CC0"},
		Parts: []article.Part{{Picture: article.Picture{Name: title + " 2.jpg", Link: title + " 2", Licence: "CC0"}}}}
}

func (d *desk) Article(_ context.Context, t article.Topic) (article.Article, error) {
	return sample(t.Title), d.errs[t.Title]
}

func (d *desk) Load(title string) (article.Article, error) {
	a, ok := d.articles[title]
	if !ok {
		return a, errDown
	}
	return a, nil
}

func (d *desk) Save(a article.Article) error {
	if d.saveErr == nil {
		d.articles[a.Topic.Title] = a
	}
	return d.saveErr
}

func (d *desk) Entries() []article.Entry { return nil }

func (d *desk) Picture(_ context.Context, link string) (image.Image, error) {
	d.asked = append(d.asked, link)
	if err := d.errs[link]; err != nil {
		return nil, err
	}
	d.pictures[link] = true
	return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
}

// shelf and album split the desk's two Has methods.
type shelf struct{ *desk }

func (s shelf) Has(title string) bool { _, ok := s.articles[title]; return ok }

type album struct{ *desk }

func (a album) Has(link string) bool { return a.pictures[link] }

func stock(d *desk, log *logLines) Stock {
	return Stock{Source: d, Library: shelf{d}, Pictures: album{d}, Log: log}
}

func TestAnArticleIsFetchedAndKept(t *testing.T) {
	t.Parallel()
	d, log := newDesk(), &logLines{}
	s := stock(d, log)
	if err := s.Fetch(t.Context(), article.Topic{Title: "Vega"}); err != nil || !s.Library.Has("Vega") {
		t.Fatalf("fetching: %v", err)
	}
	if a, ok := s.Kept("Vega"); !ok || a.Name != "Vega" {
		t.Errorf("kept %+v, %v", a, ok)
	}
	if _, ok := s.Kept("Lost"); ok {
		t.Error("an article never kept was read")
	}
	log.want(t, "Lost")
	d.errs["Sirius"] = ErrNoArticle
	if err := s.Fetch(t.Context(), article.Topic{Title: "Sirius"}); !errors.Is(err, ErrNoArticle) || s.Library.Has("Sirius") {
		t.Errorf("a topic with no article: %v", err)
	}
	d.saveErr = errDown
	if err := s.Fetch(t.Context(), article.Topic{Title: "Rigel"}); !errors.Is(err, errDown) || !strings.Contains(err.Error(), "Rigel") {
		t.Errorf("one that cannot be kept: %v", err)
	}
}

// Pictures are fetched once; a refusal, a stop and several failures in a row
// each end it.
func TestTheArticlesPicturesAreKept(t *testing.T) {
	t.Parallel()
	topics := []article.Topic{{Title: "Unkept"}, {Title: "A"}, {Title: "B"}}
	filled := func() *desk {
		d := newDesk()
		d.articles["A"], d.articles["B"] = sample("A"), sample("B")
		return d
	}
	d, log := filled(), &logLines{}
	stock(d, log).Bodies(t.Context(), topics)
	stock(d, log).Bodies(t.Context(), topics)
	if !slices.Equal(d.asked, []string{"A 1", "A 2", "B 1", "B 2"}) {
		t.Errorf("asked for %q", d.asked)
	}
	log.want(t, "Unkept", "Unkept")

	d = filled()
	d.errs["A 1"] = fmt.Errorf("HTTP 429: %w", ErrRefused)
	stock(d, &logLines{}).Bodies(t.Context(), topics)
	if len(d.asked) != 1 {
		t.Errorf("after a refusal asked for %q", d.asked)
	}
	d = filled()
	for _, link := range []string{"A 1", "A 2", "B 1", "B 2"} {
		d.errs[link] = errDown
	}
	stock(d, &logLines{}).Bodies(t.Context(), topics)
	if len(d.asked) != GiveUpAfter {
		t.Errorf("with the network down asked for %q", d.asked)
	}
	d, log = filled(), &logLines{}
	d.errs["A 1"] = context.Canceled
	ctx, stop := context.WithCancel(t.Context())
	stop()
	stock(d, log).Bodies(ctx, topics[1:])
	if len(d.asked) != 1 || len(log.lines) != 0 {
		t.Errorf("once stopped asked for %q, log %q", d.asked, log.lines)
	}
}

// An article's parts come in order, pictures holding their places, then its
// credits; letters the font lacks are left out.
func TestAnArticleIsWordedWithItsCredits(t *testing.T) {
	t.Parallel()
	first := article.Picture{Name: "Crab.jpg", Link: "1", Licence: "Public domain", Author: "NASA.", Caption: "The nebula", Width: 40, Height: 30}
	second := article.Picture{Name: "Pulsar.png", Link: "2", Licence: "CC BY 4.0", Width: 20, Height: 20}
	r := Word(article.Article{Topic: article.Topic{Title: "Crab Nebula"}, Name: "Crab Nebula 蟹", Short: "Remnant", Address: "example.com/7", Revision: 7, Main: first,
		Parts: []article.Part{{Text: "Opening."}, {Text: "History", Heading: true}, {Text: "蟹状星雲"}, {Picture: second}, {Picture: article.Picture{Link: "3"}}}},
		func(r rune) bool { return r < 0x3000 })
	if r.Name != "Crab Nebula" || r.View.Title != r.Name || r.Short != "Remnant" || len(r.Pictures) != 2 || r.Pictures[0] != first || r.Pictures[3] != second {
		t.Fatalf("reading %+v", r)
	}
	want := []story.Block{
		{Size: image.Pt(40, 30), Caption: "The nebula"},
		{Text: "Opening."},
		{Text: "History", Heading: true},
		{Size: image.Pt(20, 20)},
		{Text: "Credits", Heading: true},
		{Text: `Words: "Crab Nebula", Wikipedia, revision 7, CC BY-SA 4.0. example.com/7`},
		{Text: `Picture: "Crab". NASA. Public domain.`},
		{Text: `Picture: "Pulsar". author not stated. CC BY 4.0.`},
	}
	if !slices.Equal(r.View.Body, want) {
		t.Errorf("body %+v\nwant %+v", r.View.Body, want)
	}
}
