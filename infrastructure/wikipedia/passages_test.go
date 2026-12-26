package wikipedia

import (
	"context"
	"errors"
	"testing"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/passage"
)

// shelf holds articles by revision.
type shelf map[int64]article.Article

func (s shelf) At(_ context.Context, _ article.Topic, revision int64) (article.Article, error) {
	a, ok := s[revision]
	if !ok {
		return a, errors.New("no such revision")
	}
	return a, nil
}

// A sentence that is not its article's stops an app's data being made.
func TestCheckingTheWords(t *testing.T) {
	t.Parallel()
	from := shelf{7: {Name: "Ash", Parts: []article.Part{{Text: "Ash is a star. It is old."}}}}
	for name, c := range map[string]struct {
		says passage.Passage
		want error
	}{
		"held":            {passage.Passage{Article: "Ash", Revision: 7, Sentences: []string{"It is old."}}, nil},
		"another article": {passage.Passage{Article: "Birch", Revision: 7}, ErrRevision},
		"changed":         {passage.Passage{Article: "Ash", Revision: 7, Sentences: []string{"It is new."}}, ErrSentence},
	} {
		if err := Check(t.Context(), from, map[string]passage.Passage{"Ash": c.says}); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := Check(t.Context(), from, nil, map[string]passage.Passage{"x": {Revision: 8}}); err == nil {
		t.Error("a revision that is not there is taken")
	}
	both := Check(t.Context(), from, map[string]passage.Passage{"Birch": {Article: "Birch", Revision: 7}, "Ash": {Article: "Ash", Revision: 7, Sentences: []string{"It is new."}}})
	if !errors.Is(both, ErrRevision) || !errors.Is(both, ErrSentence) {
		t.Errorf("of two faults only these are told: %v", both)
	}
	if a, err := (Pinned{from, 7}).Article(t.Context(), article.Topic{}); err != nil || a.Name != "Ash" {
		t.Errorf("the revision is %q: %v", a.Name, err)
	}
}
