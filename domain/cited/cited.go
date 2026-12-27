// Package cited is what an atlas shows in the words and pictures of others, each with
// the source it is from.
package cited

// Source is where words or figures are from. Revision is that of a Wikipedia article; 0 for
// any other source.
type Source struct {
	Name, Address, Licence string
	Revision               int64 `json:",omitempty"`
}

// FromWiki is how the name of a source that is one of Wikipedia's articles starts.
const FromWiki = "Wikipedia: "

// Words are whole sentences of one source, unchanged.
type Words struct {
	Sentences []string
	From      Source
}

// Picture is a photograph of others. File is its name where it was published, Address the
// page that tells of it and Sum the SHA-256 of the copy an atlas's own is made from.
type Picture struct {
	File, Address, Maker, Licence, LicenceAddress, Copy, Sum string
}

// Sources are those of some words, each once.
func Sources(of []Words) (out []Source) {
	seen := map[Source]bool{}
	for _, w := range of {
		if !seen[w.From] {
			seen[w.From] = true
			out = append(out, w.From)
		}
	}
	return out
}
