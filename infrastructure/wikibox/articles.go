package wikibox

import (
	"context"
	"errors"
	"fmt"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/wikipedia"
)

// ErrArticle is a passage recorded under another article's revision.
var ErrArticle = errors.New("the revision is another article's")

// Articles reads an article at a revision.
type Articles interface {
	At(ctx context.Context, t article.Topic, revision int64) (article.Article, error)
}

// Pinned reads articles at one revision.
type Pinned struct {
	Articles
	Revision int64
}

// Article is the article at the revision.
func (p Pinned) Article(ctx context.Context, t article.Topic) (article.Article, error) {
	return p.At(ctx, t, p.Revision)
}

// Check holds every sentence of some passages to its article's revision; it answers every fault there is.
func Check(ctx context.Context, from Articles, of ...map[string]passage.Passage) (faults error) {
	for _, about := range of {
		for key, p := range about {
			a, err := from.At(ctx, article.Topic{Title: p.Article}, p.Revision)
			if err == nil && a.Name != p.Article {
				err = fmt.Errorf("%w: %d is of %q, not %q", ErrArticle, p.Revision, a.Name, p.Article)
			}
			if err == nil {
				err = wikipedia.Holds(a, p.Sentences)
			}
			if err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			}
		}
	}
	return faults
}
