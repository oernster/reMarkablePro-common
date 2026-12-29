// Package leaves is an app whose pages are made of blocks. An app answers for each place in it a Leaf,
// which says what stands on the page as data: words, facts, rows, photographs and drawings, each with
// what a tap on it does. The desk here keeps where the reader is; ui/leaf lays the blocks out in the
// real font and draws them.
package leaves

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
)

// Column is a part of the landscape page, as wide as its share of all.
type Column struct {
	Share  float64
	Blocks []Block
}

// Listing is a list that may take more than a page: how many rows it has and how many of them stand on
// a page of each layout.
type Listing struct{ Rows, Wide, Tall int }

// Leaf is one page.
type Leaf struct {
	Title, Kind, Credit string
	// Clear keeps a credit of two lines clear of the buttons over it on a tall page.
	Clear bool
	// Called is what a bookmark of the page is called; the title where it is empty.
	Called string
	// Article is the title of the article that Read has fetched; empty for none.
	Article string
	// Matter is the one thing the page is about, which may be written about; none has no key.
	Matter atlas.Thing
	// Middle is the control along the foot between Contents and Find: the way back or the way on. One
	// with no label is not there.
	Middle Button
	// Before and After are where the arrows of a page with Arrows go; one without anywhere to go has no
	// act and is grey.
	Arrows        bool
	Before, After Act
	// Listing is that of the list on the page; arrows turn its pages where it takes more than one.
	Listing Listing

	// Wide are the columns of the landscape layout, Tall the blocks of the portrait one.
	Wide []Column
	Tall []Block
	// Foot are the buttons under them.
	Foot []Button
}

// Entry is a thing that Find finds. Within is what is told of it, in which Find looks last; empty to be found by name
// alone.
type Entry struct {
	Name, Under string
	Also        []string
	Within      []string
	// Further are names that find it after all that is found by its own.
	Further []atlas.Further
	// Key is what its notebook is kept under; empty for what no one writes about.
	Key  string
	Link Link
	// Passing is one of the reader's own, which comes and goes: Find, whose list is made once, leaves it
	// out while its notebook is found by Key.
	Passing bool
	// Leads has Find show it before all that does not.
	Leads bool
}

// Tile is a subject on the front page: Draw is over its name and Count.
type Tile struct {
	Name, Count string
	Draw        Drawing
}

// Day is a thing of the day.
type Day struct {
	Heading, Name, Under string
	Words                []string
	Picture              Picture
	Link                 Link
}

// Front is the front page: the thing of the day and a tile for each subject, the last one double. One with a Second
// thing of the day has the two in boxes of one size.
type Front struct {
	Heading, Name, Under string
	Words                []string
	Picture              Picture
	Link                 Link
	Tiles                []Tile
	Note                 string
	Second               Day
}

// Book is an app: what it answers for each place.
type Book interface {
	// Subjects are the names of the subjects in the order of the tiles.
	Subjects() []string
	// Rack is the dials: the settings of the laboratory and the choices that stay as they were left.
	Rack() dials.Rack
	// Leaf is the page at a place, with the dials as they stand; false where there is none.
	Leaf(at Link, set dials.Set) (Leaf, bool)
	Front() Front
	// Entries are the things of a subject that Find finds; Behind its part of About these figures.
	Entries(subject Subject) []Entry
	Behind(subject Subject) []string
	// Settled is what the dials come to once the reader has set one of them: those that depend on it are
	// put right.
	Settled(set dials.Set, turned string) dials.Set
	// NotFor ends every subject's part of About these figures.
	NotFor() string
}

// Finder is a Book that has a name of its own for Find, which stands over its search.
type Finder interface{ FindTitle() string }

// Jotter is a Book with pages that are written on: each Pen of a page names the place its words go to.
type Jotter interface {
	// Penned says whether a subject has such pages.
	Penned(of Subject) bool
	// Put has other words in a place. Keep saves what was put; it answers whether the page showing has
	// something else to say for it.
	Put(slot string, w ink.Words)
	Keep() (says bool)
}

// PagesOf are pages of a subject that are of no one thing, each found by its title.
func PagesOf(b Book, of Subject, views ...string) (out []Entry) {
	for _, v := range views {
		to := At(of, v, "")
		page, _ := b.Leaf(to, dials.Set{})
		out = append(out, Entry{Name: page.Title, Under: "a page of " + b.Subjects()[of-1], Link: to})
	}
	return out
}
