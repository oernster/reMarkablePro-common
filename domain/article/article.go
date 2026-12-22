// Package article is an encyclopaedia's article as an app keeps it: its words
// and headings in order, its pictures with their credits and which of its
// letters can be drawn.
package article

// Topic is what an article is asked for by: its title. Category is the key of
// the subject an app groups it under, empty for none; Picture names the Wikimedia
// Commons file to use where the article's own main picture is not.
type Topic struct{ Title, Category, Picture string }

// Picture is one of an article's pictures: the address of the copy fetched,
// its size, its caption and who made it under what licence. Name is its file
// name, which credits it when there is no caption.
type Picture struct {
	Name, Link, Caption, Author, Licence string
	Width, Height                        int
}

// Usable reports whether the picture can be shown: it has an address and
// states its licence.
func (p Picture) Usable() bool { return p.Link != "" && p.Licence != "" }

// Part is one piece of an article in order: a heading or a paragraph (Text),
// else a picture.
type Part struct {
	Text    string
	Heading bool
	Picture Picture
}

// Article is a topic as fetched: its name as Wikipedia writes it, its short
// description, its address and revision, its main picture (none when it has
// no usable one) and its body.
type Article struct {
	Topic    Topic
	Name     string
	Short    string
	Address  string
	Revision int64
	Main     Picture
	Parts    []Part
}

// Opening is the article's first paragraph.
func (a Article) Opening() string {
	for _, p := range a.Parts {
		if p.Text != "" && !p.Heading {
			return p.Text
		}
	}
	return ""
}

// Body is the article as the reader shows it: its parts, led by the main
// picture when no part shows it.
func (a Article) Body() []Part {
	if !a.Main.Usable() {
		return a.Parts
	}
	for _, p := range a.Parts {
		if p.Picture.Name == a.Main.Name {
			return a.Parts
		}
	}
	return append([]Part{{Picture: a.Main}}, a.Parts...)
}

// Pictures are the body's pictures in order, each once.
func (a Article) Pictures() []Picture {
	var out []Picture
	held := map[string]bool{}
	for _, p := range a.Body() {
		if p.Picture.Usable() && !held[p.Picture.Link] {
			held[p.Picture.Link] = true
			out = append(out, p.Picture)
		}
	}
	return out
}

// Entry is an article as a list names it.
type Entry struct {
	Topic       Topic
	Name, Short string
}

// Entry is the article's line in a list.
func (a Article) Entry() Entry { return Entry{Topic: a.Topic, Name: a.Name, Short: a.Short} }
