// Package passage is what an app says in words of others: whole sentences of
// a Wikipedia article at a recorded revision, unchanged.
package passage

import "strings"

// Passage is what is said about one thing and the article it is from.
type Passage struct {
	Article   string
	Revision  int64
	Sentences []string
}

// Text is the sentences one after another.
func (p Passage) Text() string { return strings.Join(p.Sentences, " ") }
