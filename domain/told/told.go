// Package told is what the records of an app say in more than whole sentences: words under a label
// of their own, facts and printed figures.
package told

import (
	"strings"

	"remarkablepro-common/domain/cited"
)

// Aside is a sentence that would not say on its own what it speaks of, with the label that does.
// It is shown under that label, never among the other words.
type Aside struct {
	Label string
	Words cited.Words
}

// Shortened is one sentence with something taken out: Words have "[...]" wherever that was and Whole
// is the sentence of the source, which no page writes.
type Shortened struct {
	Words cited.Words
	Whole string
}

// Fact is a named thing said of another with its source; Note is what a source adds to it. From has
// no name where the record's own words are the source.
type Fact struct {
	Name, Value, Note string
	From              cited.Source
}

// Figure is a value as its source prints it, unit and all.
type Figure struct{ Name, Value string }

// Ref names a page by its sort and the ID of what it is of: "thing/moka".
type Ref string

// Of is the sort and the ID.
func (r Ref) Of() (sort, id string) {
	sort, id, _ = strings.Cut(string(r), "/")
	return sort, id
}
