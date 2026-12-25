package wikipedia

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/domain/article"
)

// ErrSentence is a sentence that is not in an article's revision word for word.
var ErrSentence = errors.New("a sentence is not in the article")

// Holds checks that each of sentences is in a word for word.
func Holds(a article.Article, sentences []string) error {
	for _, s := range sentences {
		if !slices.ContainsFunc(a.Parts, func(p article.Part) bool { return strings.Contains(p.Text, s) }) {
			return fmt.Errorf("%w: %q", ErrSentence, s)
		}
	}
	return nil
}

// Latest reads an article as it stands now.
type Latest interface {
	Article(ctx context.Context, t article.Topic) (article.Article, error)
}

// sentence is the end of one, as near as whoever picks sentences needs.
var sentence = regexp.MustCompile(`([.!?]["”)]?) ([A-Z])`)

// Tell writes the sentences of an article with its revision, its picture and
// the picture's credits, for picking those an app shows.
func Tell(ctx context.Context, out io.Writer, from Latest, title string) error {
	a, err := from.Article(ctx, article.Topic{Title: title})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s @ %d\npicture %q %dx%d by %q under %q\n", a.Name, a.Revision, a.Main.Name, a.Main.Width, a.Main.Height, a.Main.Author, a.Main.Licence)
	n := 0
	for _, p := range a.Parts {
		if p.Heading {
			fmt.Fprintf(out, "== %s\n", p.Text)
			continue
		}
		if p.Text == "" {
			continue
		}
		for s := range strings.SplitSeq(sentence.ReplaceAllString(p.Text, "$1\n$2"), "\n") {
			fmt.Fprintf(out, "%d %s\n", n, s)
			n++
		}
	}
	return nil
}
