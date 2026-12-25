package wikipedia

import (
	"context"
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/domain/article"
)

// latest answers one made-up article, else its error.
type latest struct {
	is  article.Article
	err error
}

func (l latest) Article(context.Context, article.Topic) (article.Article, error) {
	return l.is, l.err
}

func robin() article.Article {
	return article.Article{Name: "Robin", Revision: 5, Main: article.Picture{Name: "A.jpg", Author: "Someone", Licence: "CC BY 4.0"}, Parts: []article.Part{
		{Heading: true, Text: "Looks"}, {}, {Text: "It is small. It lives in gardens."}, {Text: "It is red: and brown."},
	}}
}

// A sentence is taken only as its article has it, word for word.
func TestASentenceMustBeInItsArticle(t *testing.T) {
	t.Parallel()
	if err := Holds(robin(), []string{"It is small.", "It is red: and brown."}); err != nil {
		t.Error(err)
	}
	if err := Holds(robin(), []string{"It is small.", "It is large."}); !errors.Is(err, ErrSentence) || !strings.Contains(err.Error(), "large") {
		t.Errorf("a changed sentence: %v", err)
	}
}

func TestAnArticleIsTold(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	if err := Tell(t.Context(), &out, latest{is: robin()}, "Robin"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Robin @ 5\n", `by "Someone" under "CC BY 4.0"`, "== Looks\n0 It is small.\n1 It lives in gardens.\n2 It is red: and brown.\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is not in %q", want, out.String())
		}
	}
	if Tell(t.Context(), &out, latest{err: errors.New("gone")}, "Another") == nil {
		t.Error("an article that cannot be had was told")
	}
}
