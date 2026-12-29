// Package ledger is a small app of leaves that keeps a diary, for the tests of the diary, of its pages and of
// their painter: tastings, recipes and batches with what an app has of its own put as short as it goes. Only
// test files may import it.
package ledger

import (
	"errors"
	"slices"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit"
)

// Mine is the only subject.
const Mine leaves.Subject = 1

// The sorts and the views of their pages.
const (
	Tasting = "tasting"
	Recipe  = "recipe"
	Batch   = "batch"
	Listed  = "listed"
	Side    = "side"
)

// Hidden is a fact that covers the name of an entry.
const Hidden = "hidden"

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.March, Day: 14}

// ErrFull is what a store that is told to fail answers.
var ErrFull = errors.New("the disk is full")

// Store keeps entries in memory.
type Store struct {
	All     []record.Entry
	Most    int
	ReadErr error
	Err     error
}

func (s *Store) Read() ([]record.Entry, error) { return slices.Clone(s.All), s.ReadErr }
func (s *Store) Highest() int                  { return s.Most }
func (s *Store) Write(all []record.Entry) error {
	if s.Err == nil {
		s.All = slices.Clone(all)
	}
	return s.Err
}

// Copies keeps copies in memory by their days.
type Copies struct {
	Kept   map[string][]record.Entry
	Tables []diary.Table
	Bad    *diary.Broken
	Err    error
}

func (c *Copies) Where() string { return "/somewhere/copies" }

func (c *Copies) Write(day dates.Date, all []record.Entry, tables []diary.Table) error {
	if c.Err != nil {
		return c.Err
	}
	if c.Kept == nil {
		c.Kept = map[string][]record.Entry{}
	}
	c.Kept[day.Format(diary.DayFolder)], c.Tables = slices.Clone(all), tables
	return nil
}

func (c *Copies) Days() (out []string, err error) {
	for day := range c.Kept {
		out = append(out, day)
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out, c.Err
}

func (c *Copies) Read(day string) ([]record.Entry, *diary.Broken) {
	if c.Bad != nil {
		return nil, c.Bad
	}
	return c.Kept[day], nil
}

func named(id, name string, kind record.Kind) record.Field {
	return record.Field{ID: id, Name: name, Kind: kind}
}

var (
	itsName = named(diary.Name, "Its name", record.Written)
	pieces  = record.Field{ID: diary.Pieces, Name: "Pieces", Kind: record.Figure, Least: 1, Most: 1000}
	// Sorts are what the diary keeps.
	Sorts = []diary.Sort{
		{ID: Tasting, One: "tasting", Many: "tastings", Title: "A tasting", View: Tasting, List: leaves.Place{View: Listed}, Rated: true, Marks: "Its taste words", File: "tastings.csv", Fields: []record.Field{
			itsName, {ID: "kind", Name: "Kind", Kind: record.Choice, Names: []string{"Dark", "Milk", "White"}}, named("origin", "Origin", record.Choice),
			{ID: "cocoa", Name: "Cocoa", Kind: record.Figure, Unit: "%", Least: 1, Most: 100}, named("lot", "Lot", record.Short), named("on", "Tasted on", record.Day), {ID: "taste", Name: "Taste", Kind: record.Written, Outcome: true},
		}},
		{ID: Recipe, One: "recipe", Many: "recipes", Title: "My recipe", View: Recipe, List: leaves.Place{View: Listed, ID: Recipe}, File: "recipes.csv", Fields: []record.Field{itsName, named(diary.How, "How it is made", record.Written), pieces}},
		{ID: Batch, One: "batch", Many: "batches", Title: "My batch", View: Batch, List: leaves.Place{View: Listed, ID: Batch}, Rated: true, Logged: true, File: "batches.csv", Fields: []record.Field{
			itsName, pieces, {ID: "end", Name: "End point", Kind: record.Figure, Unit: " °C", Most: 200, Outcome: true},
		}},
	}
)

// Book is the app.
type Book struct {
	*diary.Diary
	Store  *Store
	Copies *Copies
	Notes  *testkit.Notebooks[string]
	Log    *testkit.Log
}

// Open is the app over what a store and some copies hold.
func Open(store *Store, copies *Copies) *Book {
	b := &Book{Store: store, Copies: copies, Notes: &testkit.Notebooks[string]{}, Log: &testkit.Log{}}
	origins := make([]string, 0, 26*2)
	for c := 'A'; c <= 'Z'; c++ {
		origins = append(origins, string(c)+"land", string(c)+"ia")
	}
	b.Diary = diary.Open(diary.App{
		Name: "Ledger", Called: "My ledger", Subject: Mine, Sorts: Sorts,
		Covers: func(e record.Entry) string { return e.Facts[Hidden] },
		Place: func(e record.Entry, _ string) leaves.Place {
			return leaves.Place{View: e.Sort, ID: b.Page(e).ID}
		},
		Choosing: map[string]diary.Choosing{
			"kind":   {Title: "Its kind", Wide: 3, Tall: 2, Low: 120, Most: 230, Under: []leaves.Block{diary.Said("As the wrapper says.")}},
			"origin": {Title: "Its origin", Bar: "Countries", Names: origins, Wide: 4, Tall: 3, EachWide: 36, EachTall: 36, Low: 60, Most: 96, Other: true},
		},
		Recipes: diary.Recipes{
			Sort: Recipe, Batch: Batch, Credit: "Made up for the tests.", See: []leaves.Button{{Label: "Hot sugar", Act: leaves.To(leaves.At(Mine, Listed, ""))}},
			Held: []diary.Held{
				{ID: "fudge", Name: "Plain fudge", Under: "of today", Lines: []string{"500 g sugar", "1.5 kg of milk", "2 cups butter", "a pinch of salt"}, Link: leaves.At(Mine, Listed, "")},
				{ID: "old", Name: "Old toffee", Under: "1891", Link: leaves.At(Mine, Listed, "")},
			},
			Begun: func(e record.Entry) record.Entry { return e },
		},
	}, diary.Deps{Store: store, Books: b.Notes, Copies: copies, Today: func() dates.Date { return Today }, Log: b.Log})
	return b
}

// Stroke is a line drawn by the pen.
func Stroke(x, y float64) ink.Words {
	return ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: x, Y: y, W: 4}, {X: x + 200, Y: y + 40, W: 4}})}}
}

// Full are entries of each sort: named by keys or by hand, rated, with a recipe and a log.
func Full() []record.Entry {
	on := func(no int, sort string, day int, name ink.Words) record.Entry {
		return record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: time.March, Day: day}}.Writing(diary.Name, name)
	}
	typed := func(s string) ink.Words { return ink.Words{Typed: s} }
	goes := []record.Ingredient{{Name: "Sugar", Grams: "500", Price: "2"}, {Name: "Milk", Grams: "150", Price: "1.2"}, {Name: "2 cups butter"}}
	return []record.Entry{
		on(1, Tasting, 13, typed("Plain dark")).Rated(5).With("kind", "Dark").With("cocoa", "70").With("origin", "Aland").Marked("berry").Marked("honey").Writing("taste", Stroke(0, 0)),
		on(2, Tasting, 12, Stroke(30, 10)).Rated(3),
		on(3, Tasting, 11, ink.Words{}).With("lot", "A lot number that is a good deal longer than any line of the page has room for at all"),
		{No: 4, Sort: Recipe, Day: dates.Date{Year: 2026, Month: time.March, Day: 10}, Lines: goes, Words: map[string]ink.Words{diary.Name: typed("Fudge"), diary.How: Stroke(5, 5)}, Facts: map[string]string{diary.Pieces: "36", diary.FromHeld: "fudge"}},
		on(5, Batch, 11, typed("Fudge, first go")).Holding(0, goes[0]).Holding(1, goes[1]).With("end", "114.5").With(diary.Pieces, "36").Linked(diary.OfRecipe, 4).Logged(record.Reading{Minute: 3, Celsius: 62}).Logged(record.Reading{Celsius: 20}).Rated(4),
		on(6, Batch, 12, typed("Fudge, second go")),
	}
}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return []string{"My ledger"} }

// Rack is no dials and Settled leaves them.
func (*Book) Rack() dials.Rack                          { return dials.Rack{} }
func (*Book) Settled(set dials.Set, _ string) dials.Set { return set }

// NotFor and Behind are what About these figures says.
func (*Book) NotFor() string                 { return "Not for anything but tests." }
func (*Book) Behind(leaves.Subject) []string { return []string{"Whoever wrote it."} }

// Entries are those of the diary, which Find leaves out.
func (b *Book) Entries(leaves.Subject) []leaves.Entry { return b.Diary.Entries() }

func slip(r leaves.Room) []leaves.Mark {
	return []leaves.Mark{leaves.Box(0, 0, r.W, r.H, leaves.Fill{Hue: leaves.White}, 5), leaves.Hand{Strokes: Stroke(0, 0).Strokes, X: 20, Y: 20, W: r.W - 40, H: r.H - 40, Most: 6, Middled: true}}
}

// Front is the front page.
func (*Book) Front() leaves.Front {
	return leaves.Front{Heading: "Of the day", Name: "Nothing", Under: "at all", Words: []string{"It is told of in a sentence."}, Picture: leaves.Picture{Key: "a photograph", W: 400, H: 300}, Link: leaves.At(Mine, "", ""), Tiles: []leaves.Tile{{Name: "My ledger", Count: "yours to write", Draw: slip}}}
}

// Leaf is a page: one that every diary has or one of the few here.
func (b *Book) Leaf(at leaves.Link, _ dials.Set) (leaves.Leaf, bool) {
	if of, shared := b.Shared(at); shared {
		return of, true
	}
	home := leaves.Button{Label: "Home", Act: leaves.To(b.Home())}
	e, has := b.One(at.ID)
	switch {
	case at.View == "" && b.Empty():
		return b.First(leaves.Button{}, []leaves.Item{{Name: "A tasting", Under: "what it is and how it tasted", Act: b.Beginning(Tasting)}, {Name: "A batch", Under: "what you made", Act: b.Beginning(Batch)}}, leaves.Button{Label: "New tasting", Act: b.Beginning(Tasting)}, b.Bringing()), true
	case at.View == "":
		all := diary.ByRating(b.All(Tasting))
		sort := func(label, id string) leaves.Button {
			return leaves.Button{Label: label, Act: leaves.To(leaves.At(Mine, Listed, id))}
		}
		return diary.Both(b.Diary.Leaf("My ledger", "", sort("All", ""), leaves.Button{Label: "New tasting", Act: b.Beginning(Tasting)}, sort("Recipes", Recipe), sort("Batches", Batch)),
			leaves.Entries{Rows: b.Kept(all, "taste", b.Opens)}, leaves.See{Ways: []leaves.Button{{Label: "A copy", Act: leaves.To(b.Link(diary.CopyView, 0, ""))}, {Label: "Side by side", Act: leaves.To(b.Picking(Tasting, ""))}, b.Copying()}}), true
	case at.View == Listed:
		return b.listed(at.ID, home), true
	case at.View == diary.PickView:
		return b.Pick(b.All(at.ID), at.ID, at, "taste", func(with string) leaves.Link { return b.Link(Side, 0, with) }, home), true
	case at.View == Side:
		of := b.Chosen(Tasting, at.With)
		return diary.Both(b.Diary.Leaf("Side by side", "", home), b.Compare(of, true, b.SortOf(Tasting).Fields...)), len(of) > 0
	case has && at.View == e.Sort && e.Sort == Recipe:
		return b.Recipe(e), true
	case has && at.View == e.Sort:
		return b.one(e), true
	}
	return leaves.Leaf{}, false
}

func (b *Book) listed(sort string, home leaves.Button) leaves.Leaf {
	all := b.All(sort)
	if sort == "" {
		all = b.All(Tasting)
	}
	if len(all) == 0 {
		return diary.Both(b.Diary.Leaf("A list", "", home), diary.Said("There is nothing in it."))
	}
	return diary.Both(b.Diary.Leaf("A list", "", home), leaves.Entries{Rows: b.Kept(all, "", b.Opens)})
}

// one is the page of a tasting or of a batch.
func (b *Book) one(e record.Entry) leaves.Leaf {
	const low, most = 190, 300
	sort := b.SortOf(e.Sort)
	name, _ := sort.Field(diary.Name)
	left := []leaves.Block{b.Pen(e, name, low, most)}
	if taste, has := sort.Field("taste"); has {
		left = append(left, b.Pen(e, taste, low, most), b.Bare(e, taste, low, most))
	}
	var rest []record.Field
	for _, f := range sort.Fields {
		if f.Kind != record.Written {
			rest = append(rest, f)
		}
	}
	right := []leaves.Block{b.Rating(e), leaves.Lines{Title: "Tap a line to change it", Rows: b.Asked(e, rest...)}}
	if e.Sort == Batch {
		right = append(right, leaves.See{Ways: []leaves.Button{{Label: "What went in", Act: leaves.To(b.Link(diary.LinesView, e.No, ""))}}})
		if len(e.Lines) > 0 {
			right = append(right, diary.Said(diary.SaysLines(e)), leaves.See{Ways: []leaves.Button{{Label: "What it cost", Act: leaves.To(b.Link(diary.CostView, e.No, ""))}}})
		}
	}
	return diary.TwoAcross(b.Of(e, sort.Title, b.Deleting(e)...), 1, left, right)
}
