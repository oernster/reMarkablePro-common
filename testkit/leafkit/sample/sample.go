// Package sample is a small app of leaves for the tests of the pages, their painter and their crawler: a
// page for each kind of block, a list that takes more than a page and an experiment. Only test files may
// import it.
package sample

import (
	"math"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
)

// The subjects.
const (
	Things leaves.Subject = iota + 1
	Charts
	Laboratory
)

// The views of the things and those of the charts.
const (
	Thing    = "thing"
	Told     = "told"
	Shown    = "shown"
	Timeline = "timeline"
	World    = "world"
)

// The dials.
const (
	Order = "order"
	Sugar = "sugar"
	Water = "water"
)

// Listed is how many things there are; each is called by its number.
const Listed = 30

const (
	rowsWide, rowsTall = 12, 20
	credit             = "Made up for the tests."
	kind               = "Schematic"
)

// Shot is the photograph shown.
var Shot = leaves.Picture{Key: "a photograph", W: 400, H: 300}

// Book is the app.
type Book struct{}

// Subjects are the names of the subjects.
func (Book) Subjects() []string { return []string{"Things", "Charts", "Laboratory"} }

// Rack is the dials.
func (Book) Rack() dials.Rack {
	masses := dials.Dial{Least: 0, First: 400, Most: 1000, Per: 1, Taps: [][2]int{{100, 10}, {1000, 100}}}
	return dials.Rack{Order: {Least: 0, First: 0, Most: 1, Per: 1, Taps: [][2]int{{1, 1}}}, Sugar: masses, Water: masses}
}

// Settled keeps the water no more than the sugar: the other one follows the one that was turned.
func (b Book) Settled(set dials.Set, turned string) dials.Set {
	r := b.Rack()
	if sugar := r.At(set, Sugar); turned == Sugar && r.At(set, Water) > sugar {
		return r.With(set, Water, sugar)
	}
	if water := r.At(set, Water); turned == Water && r.At(set, Sugar) < water {
		return r.With(set, Sugar, water)
	}
	return set
}

// NotFor ends About these figures.
func (Book) NotFor() string { return "Not for anything but tests." }

// Behind is what stands behind a subject's pages.
func (Book) Behind(leaves.Subject) []string { return []string{"Nothing here is true."} }

func called(n int) string { return "Thing " + strconv.Itoa(n) }

func at(n int) leaves.Link { return leaves.At(Things, Thing, strconv.Itoa(n)) }

func key(n int) string { return "thing/" + strconv.Itoa(n) }

// Entries are what Find finds.
func (Book) Entries(s leaves.Subject) (out []leaves.Entry) {
	if s != Things {
		return nil
	}
	for n := range Listed {
		out = append(out, leaves.Entry{Name: called(n + 1), Under: "a thing", Also: []string{"item"}, Key: key(n + 1), Link: at(n + 1)})
	}
	return out
}

func square(r leaves.Room) []leaves.Mark {
	s := math.Min(r.W, r.H) * .8
	return []leaves.Mark{leaves.Box((r.W-s)/2, (r.H-s)/2, s, s, leaves.Fill{Hue: leaves.Orange, Pattern: "up"}, 4)}
}

// Front is the front page.
func (Book) Front() leaves.Front {
	return leaves.Front{
		Heading: "Thing of the day", Name: called(7), Under: "one of thirty", Words: []string{"It is told of in a sentence.", "Another one follows it."},
		Picture: Shot, Link: at(7), Note: "Every photograph is grey.",
		Tiles: []leaves.Tile{{Name: "Things", Count: "30 of them", Draw: leaves.Beside(Shot)}, {Name: "Charts", Count: "four", Draw: square}, {Name: "Laboratory", Count: "one experiment", Draw: square}},
	}
}

// Leaf is a page.
func (b Book) Leaf(of leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	dial := leaves.Reckoner{Rack: b.Rack(), Set: set}
	out, has := leaves.Leaf{}, true
	switch {
	case of.Subject == Things && of.View == "":
		out = things(of, dial)
	case of.Subject == Things && of.View == Thing:
		out, has = thing(of)
	case of.Subject == Things && of.View == Told:
		out = told()
	case of.Subject == Things && of.View == Shown:
		out = shown()
	case of.Subject == Charts:
		out, has = chart(of.View)
	case of.Subject == Laboratory && of.View == "":
		out = experiment(dial)
	default:
		has = false
	}
	out.Kind, out.Credit = kind, credit
	return out, has
}

func things(of leaves.Link, dial leaves.Reckoner) leaves.Leaf {
	turned := dial.At(Order)
	column := func(each int) leaves.Items {
		part, out := leaves.PartOf(Listed, each, of.From), leaves.Items{First: 160, Across: 2}
		for i := part.From; i < part.To; i++ {
			n := i + 1
			if turned == 1 {
				n = Listed - i
			}
			row := leaves.Item{Before: strconv.Itoa(1900 + n), BeforeUnder: "about", Name: called(n), Under: "what it is", End: strconv.Itoa(n) + " g", Act: leaves.To(at(n))}
			if i%2 == 0 {
				row.BeforeUnder, row.End, row.Picture = "", "", Shot
			}
			out.Rows = append(out.Rows, row)
		}
		return out
	}
	turn := func(label string, to int) leaves.Button {
		if turned == to {
			return leaves.Button{Label: label, On: true}
		}
		return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: Order, To: to})}
	}
	return leaves.Leaf{
		Title: "Things", Listing: leaves.Listing{Rows: Listed, Wide: rowsWide, Tall: rowsTall},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Bar{Title: "All of them", Right: "30"}, column(rowsWide)}}},
		Tall: []leaves.Block{column(rowsTall)},
		Foot: []leaves.Button{turn("Up", 0), turn("Down", 1), {Label: "Told", Act: leaves.To(leaves.At(Things, Told, ""))}, {Label: "Shown", Act: leaves.To(leaves.At(Things, Shown, ""))}},
	}
}

func thing(of leaves.Link) (leaves.Leaf, bool) {
	n, err := strconv.Atoi(of.ID)
	if err != nil || n < 1 || n > Listed {
		return leaves.Leaf{}, false
	}
	step := func(to int) leaves.Act {
		if to < 1 || to > Listed {
			return leaves.Act{}
		}
		return leaves.To(at(to))
	}
	long := "This is a sentence that is long enough to take more than one line of a column in either layout of the page."
	name := leaves.Name{Name: called(n), Under: "a thing with a number"}
	facts := leaves.Facts{Rows: [][2]string{{"Number", strconv.Itoa(n)}, {"What it is like", "square, orange and patterned with lines that go up"}}}
	says := leaves.Say{Words: []string{long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long}, Plus: 2}
	see := leaves.See{Title: "Look at", Ways: []leaves.Button{{Label: "How it is told", Act: leaves.To(leaves.At(Things, Told, ""))}, {Label: "This one", On: true}, {Label: "The line of time", Act: leaves.To(leaves.At(Charts, Timeline, ""))}}}
	return leaves.Leaf{
		Title: called(n), Called: "The " + called(n), Article: called(n), Matter: atlas.Thing{Key: key(n), Name: called(n)},
		Middle: leaves.Button{Label: "Things", Act: leaves.To(leaves.At(Things, "", ""))}, Arrows: true, Before: step(n - 1), After: step(n + 1),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Shot{Picture: Shot, Says: "It is grey", Low: 300}}}, {Share: 1.2, Blocks: []leaves.Block{name, facts, says, see}}},
		Tall: []leaves.Block{leaves.Shot{Picture: Shot, Tall: 700}, name, facts, says, see},
		Foot: []leaves.Button{{Label: "Read", Act: leaves.Read()}, {Label: "Charts", Act: leaves.To(leaves.At(Charts, "", ""))}},
	}, true
}

func told() leaves.Leaf {
	of := []leaves.Block{
		leaves.Say{Words: []string{"All of this is said.", "None of it is left out."}, Whole: true, Middle: true, Looks: leaves.Slanted},
		leaves.Say{Words: []string{"One.", "Two.", "Three."}, Most: 2},
		leaves.Told{Parts: [][2]string{{"First", "What stands under the first."}, {"Second", "What stands under the second."}}},
		leaves.Steps{Steps: []string{"Weigh the sugar.", "Add the water and stir until none of the sugar can be seen."}},
		leaves.Warn{Title: "Take care", Words: "It is hot.", Whose: "Nobody"}, leaves.Warn{Title: "Again", Words: "It is still hot."},
		leaves.Note{Words: "A note under it all."},
	}
	table := leaves.Table{Heads: []string{"Name", "Weight in grams", "Share"}, Rows: [][]string{{"Sugar", "400", "80%"}, {"Water", "100", "20%"}}, Acts: []leaves.Act{leaves.To(at(3))}, Shares: []float64{2, 1, 1}, Mark: "Water"}
	return leaves.Leaf{
		Title: "How it is told", Middle: back(Things),
		Wide: []leaves.Column{{Share: 1, Blocks: of}, {Share: 1, Blocks: []leaves.Block{table, leaves.Big{Label: "In all", Value: "500 g"}}}},
		Tall: append(of, leaves.Table{Heads: table.Heads, Rows: table.Rows, Shares: table.Shares, Px: 34, Low: 60, Most: 70}, leaves.Big{Label: "In all", Value: "500 g", Fill: leaves.Blue, Deep: 90}),
	}
}

func back(to leaves.Subject) leaves.Button {
	return leaves.Button{Label: Book{}.Subjects()[to-1], Act: leaves.To(leaves.At(to, "", ""))}
}

func shown() leaves.Leaf {
	ways := leaves.To(at(3))
	cards := leaves.Grid{Across: 2, Cards: []leaves.Card{
		{Name: "With a photograph", Under: []string{"", "and a line under it"}, Picture: Shot, Act: ways}, {Name: "With a drawing", Draw: square},
		{Name: "With words", Says: []string{"A sentence that is far too long to fit in what is left of the card, however small it is set, since it goes on and on and on without coming to any point at all, as this one does, line after line, until nobody can be left reading it any more.", "This one fits."}},
	}}
	names := leaves.Grid{Across: 2, Low: 100, Most: 120, Cards: []leaves.Card{{Name: "With nothing but its name"}}}
	side := leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: square, Low: 200, Weight: 1}}}, {Share: 1, Blocks: []leaves.Block{leaves.Say{Words: []string{"Beside a drawing stands what is said of it.", "It may be shortened."}}}}}, Weight: 1}
	few := leaves.Grid{Across: 2, Cards: cards.Cards[:2], Gap: 10, Px: 36, Low: 240, Most: 300}
	return leaves.Leaf{
		Title: "How it is shown", Middle: back(Things), Wide: []leaves.Column{{Share: 2, Blocks: []leaves.Block{cards}}, {Share: 1, Blocks: []leaves.Block{side, few, names}}},
		Tall: []leaves.Block{side, few, names, cards},
	}
}
