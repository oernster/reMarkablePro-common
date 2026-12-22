package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/domain/article"
)

type logLines struct{ lines []string }

func (l *logLines) Printf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func sample(title string) article.Article {
	return article.Article{
		Topic: article.Topic{Title: title, Category: "astronomy"}, Name: title, Short: "Star", Address: "example.com", Revision: 7,
		Main:  article.Picture{Name: "A.jpg", Link: "https://example.com/a.jpg", Licence: "CC0", Width: 4, Height: 3},
		Parts: []article.Part{{Text: "Words."}, {Text: "Head", Heading: true}, {Picture: article.Picture{Name: "B.jpg"}}},
	}
}

func saved(t *testing.T, l *Library, titles ...string) {
	t.Helper()
	for _, title := range titles {
		if err := l.Save(sample(title)); err != nil {
			t.Fatal(err)
		}
	}
}

// An article is there, whole, after a restart; so it is when the index has
// been lost.
func TestAnArticleIsKept(t *testing.T) {
	t.Parallel()
	dir, log := filepath.Join(t.TempDir(), "articles"), &logLines{}
	l := Open(dir, log)
	if l.Has("Vega") || len(l.Entries()) != 0 {
		t.Fatal("a new library holds something")
	}
	saved(t, l, "Vega", "Sirius")
	for range 2 {
		l = Open(dir, log)
		a, err := l.Load("Vega")
		if err != nil || !l.Has("Vega") || !reflect.DeepEqual(a, sample("Vega")) || len(l.Entries()) != 2 {
			t.Fatalf("read back %+v, %v, %d entries", a, err, len(l.Entries()))
		}
		if err := os.WriteFile(filepath.Join(dir, indexFile), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if len(log.lines) != 0 {
		t.Errorf("log %q", log.lines)
	}
}

// A damaged article and one of another format leave the library, to be
// fetched again.
func TestAnArticleThatCannotBeReadIsNotKept(t *testing.T) {
	t.Parallel()
	dir, log := t.TempDir(), &logLines{}
	l := Open(dir, log)
	saved(t, l, "Vega", "Sirius", "Rigel")
	for title, text := range map[string]string{"Vega": "{", "Sirius": `{"Format": 99}`} {
		if err := os.WriteFile(l.path(title), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.Load("Sirius"); !errors.Is(err, ErrFormat) || l.Has("Sirius") {
		t.Errorf("another format: %v, still kept %v", err, l.Has("Sirius"))
	}
	if err := os.Remove(filepath.Join(dir, indexFile)); err != nil {
		t.Fatal(err)
	}
	if again := Open(dir, log); again.Has("Vega") || !again.Has("Rigel") {
		t.Error("the index made again holds the wrong articles")
	}
	if len(log.lines) != 2 || !strings.Contains(log.lines[0], "article file") {
		t.Errorf("log %q", log.lines)
	}
}

func TestALibraryThatCannotBeWrittenSaysSo(t *testing.T) {
	t.Parallel()
	plain := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(plain, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Open(plain, &logLines{}).Save(sample("Vega")); err == nil {
		t.Error("an article was kept inside a file")
	}
}
