package atlas

import (
	"fmt"
	"slices"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/letters"
)

// Subject is an app's own type for its subjects. The zero one is the front page.
// What is kept has a subject's number, so a new one goes at the end.
type Subject interface {
	~int
	fmt.Stringer
}

// Page is an app's own type for what is showing: the subject with where the
// reader was left in each since the atlas opened.
type Page[S, P any] interface {
	comparable
	// Of is the subject; At the page with another in its place.
	Of() S
	At(S) P
	// With is the page gone to from's subject at the place from has in it.
	With(from P) P
}

// Topic is a subject as the desk uses it: what stands round the page of it that
// is showing and where the reader goes from there. An app's topics hold its desk,
// whose own methods they have as well, so no name here is one of Desk's.
type Topic[P any] interface {
	// Heading, Basis and Credits are the page's title, the word for its kind of
	// figure and its sources.
	Heading() string
	Basis() string
	Credits() string
	// Reading is the title of the article about it; empty for none.
	Reading() string
	// Mend puts what does not hold of the subject's place in p back to where the
	// subject opens the first time.
	Mend(p *P)
	// Enter goes to the page the subject opens on; Lead to the one that leads to
	// the page showing.
	Enter()
	Lead()
	// Step goes by n: -1 to what stands before, 1 to what stands after; it stays where
	// there is none.
	Step(n int)
	// Called is the name of a bookmark of the page showing.
	Called() string
	// Matter is the thing the page is about; false for a page about no one thing.
	Matter() (Thing, bool)
	// Entries are the things a search finds, each with its page.
	Entries() []Findable[P]
	// Behind is the subject's part of About these figures.
	Behind() (heading string, words []string)
}

// Keyed is a topic that finds the page of a thing by its key; the things of the
// others are found among their entries.
type Keyed[P any] interface {
	Keyed(key string) (P, bool)
}

// Thing is what a page is about, which may be written about: the key its notebook
// is kept under, what it is called and the sort it is of.
type Thing struct{ Key, Name, Sort string }

// Findable is a thing a search finds by its name and by others; Within is what is told of it, in which it is found
// after all those.
type Findable[P any] struct {
	Name, Under string
	Also        []string
	Within      []string
	Page        P
	// Further are names that find it after all that is found by its own.
	Further []Further
	// Leads has it come before all that does not, by whichever name each is found.
	Leads bool
}

// Names are what a search reads, each with the row it leads to.
type Names struct {
	folded []string
	rows   []int
}

// Add makes words lead to row.
func (n *Names) Add(row int, words ...string) {
	for _, w := range words {
		n.folded, n.rows = append(n.folded, letters.Fold(figures.OnLine(w))), append(n.rows, row)
	}
}

// Find answers the rows typed leads to, each once: those of a name that starts
// with it first.
func (n *Names) Find(typed string) (rows []int) {
	for _, i := range letters.Find(n.folded, typed) {
		if !slices.Contains(rows, n.rows[i]) {
			rows = append(rows, n.rows[i])
		}
	}
	return rows
}
