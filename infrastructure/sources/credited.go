package sources

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/freepicture"
)

// Told is some words with what they are of.
type Told struct {
	Of string
	cited.Words
}

// Passages are some words by what each is of: those of Wikipedia's articles, then those of other
// pages.
func Passages(of []Told) (articles map[string]passage.Passage, pages map[string]cited.Words) {
	articles, pages = map[string]passage.Passage{}, map[string]cited.Words{}
	for i, w := range of {
		key := fmt.Sprintf("%s (%d)", w.Of, i)
		if title, ok := strings.CutPrefix(w.From.Name, cited.FromWiki); ok {
			articles[key] = passage.Passage{Article: title, Revision: w.From.Revision, Sentences: w.Sentences}
		} else {
			pages[key] = w.Words
		}
	}
	return articles, pages
}

// Named is a photograph to be made with the name of what is on it.
type Named struct {
	Shot
	Name string
}

// Shots are some photographs without their names.
func Shots(of []Named) (out []Shot) {
	for _, s := range of {
		out = append(out, s.Shot)
	}
	return out
}

// Heads are the words over each list of a file of credits, then what stands under the last.
type Heads struct{ Photographs, Articles, Pages, Foot string }

// cropped stands after the licence of a photograph of which only a part shows.
const cropped = ", cropped"

// Credited is a file of credits: the photographs with their makers, then every other source once
// and by name, the articles of Wikipedia first.
func Credited(heads Heads, shots []Named, from []cited.Source) string {
	var photographs, articles, pages strings.Builder
	for _, s := range shots {
		licence := link(s.Licence, s.LicenceAddress)
		if !s.Part.Empty() {
			licence += cropped
		}
		fmt.Fprintf(&photographs, "| %s | %s | %s | %s |\n", freepicture.Cell(s.Name), link(s.File, s.Address), freepicture.Cell(s.Maker), licence)
	}
	from = slices.SortedFunc(slices.Values(from), func(a, b cited.Source) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Address, b.Address))
	})
	for _, s := range slices.CompactFunc(from, func(a, b cited.Source) bool { return a.Name == b.Name && a.Address == b.Address }) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			fmt.Fprintf(&articles, "- %s\n", link(title, s.Address))
			continue
		}
		at, _ := freepicture.Licence(s.Licence)
		fmt.Fprintf(&pages, "| %s | %s |\n", link(s.Name, s.Address), link(s.Licence, at))
	}
	return heads.Photographs + photographs.String() + heads.Articles + articles.String() + heads.Pages + pages.String() + heads.Foot
}

// link is a name in a table with the address it leads to; the name alone without one.
func link(name, address string) string {
	if name = freepicture.Cell(name); address != "" {
		name = "[" + name + "](" + address + ")"
	}
	return name
}
