package wikipedia

import (
	"context"
	"errors"
	"fmt"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/passage"
)

// ErrRevision is a passage recorded under another article's revision.
var ErrRevision = errors.New("the revision is another article's")

// Revisions reads an article at a revision.
type Revisions interface {
	At(ctx context.Context, t article.Topic, revision int64) (article.Article, error)
}

// Pinned reads articles at one revision.
type Pinned struct {
	Revisions
	Revision int64
}

// Article is the article at the revision.
func (p Pinned) Article(ctx context.Context, t article.Topic) (article.Article, error) {
	return p.At(ctx, t, p.Revision)
}

// Check holds every sentence of some passages to its article's revision; it
// answers every fault there is, each with the key of its passage.
func Check(ctx context.Context, from Revisions, of ...map[string]passage.Passage) (faults error) {
	for _, about := range of {
		for key, p := range about {
			if _, err := Held(ctx, from, article.Topic{Title: p.Article}, p); err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			}
		}
	}
	return faults
}

// Held is the article of t at p's revision, which must be p's own and hold every
// sentence of it.
func Held(ctx context.Context, from Revisions, t article.Topic, p passage.Passage) (article.Article, error) {
	a, err := from.At(ctx, t, p.Revision)
	if err != nil {
		return a, err
	}
	if a.Name != p.Article {
		return a, fmt.Errorf("%w: %d is of %q, not %q", ErrRevision, p.Revision, a.Name, p.Article)
	}
	return a, Holds(a, p.Sentences)
}
