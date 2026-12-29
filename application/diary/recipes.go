package diary

import (
	"cmp"
	"strconv"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/record"
)

// The pages of the reader's own recipes: those held in the app to copy one of and one made more or less.
const (
	HeldView  = "held"
	ScaleView = "scale"
)

// How is the field of a recipe that tells how it is made, FromHeld the fact of which one it was begun from.
const (
	How      = "how"
	FromHeld = "from"
)

// OfRecipe is what a batch has the number of its recipe under.
const OfRecipe = "recipe"

// Held is a recipe held in the app: Lines are its amounts as it has them.
type Held struct {
	ID, Name, Under string
	Lines           []string
	Link            leaves.Link
}

// Recipes says which sorts are the recipes and the batches made from them, what the app holds of them and
// where a tap from one leads. Begun is a batch as it begins, with what is known of it already. Piece and Many are
// what one and several of what a batch makes are called, Fixed what does not grow with a recipe; each has a usual word.
type Recipes struct {
	Sort, Batch string
	Held        []Held
	Credit      string
	See         []leaves.Button
	Begun       func(record.Entry) record.Entry
	Piece, Many string
	Fixed       string
}

func (r Recipes) held(id string) (Held, bool) {
	for _, h := range r.Held {
		if h.ID == id {
			return h, true
		}
	}
	return Held{}, false
}

// copyOf is a recipe of the reader's own, begun from one held in the app.
func (d *Diary) copyOf(h Held) record.Entry {
	e := record.Entry{Sort: d.Recipes.Sort}.Writing(Name, ink.Words{Typed: h.Name}).With(FromHeld, h.ID)
	for no, printed := range h.Lines {
		name, grams := kitchen.Weighed(printed)
		e = e.Holding(no, record.Ingredient{Name: name, Grams: grams})
	}
	return e
}

// Copying is the way to the recipes held in the app.
func (d *Diary) Copying() leaves.Button { return way("Copy one held here", d.Link(HeldView, 0, "")) }

// heldOnes is the list to copy one from.
func (d *Diary) heldOnes(from int) leaves.Leaf {
	const wide, tall = 14, 14
	rows := make([]leaves.Item, len(d.Recipes.Held))
	for i, h := range d.Recipes.Held {
		rows[i] = leaves.Item{Name: h.Name, Under: h.Under, Act: leaves.Write(func() leaves.Link { return d.Page(d.Add(d.copyOf(h))) })}
	}
	return compendium.List{
		Title: "Copy one held here", Kind: Yours, Credit: d.Recipes.Credit, Rows: rows, Wide: wide, Tall: tall,
		Over: []leaves.Block{Said("A tap makes a copy that is yours to change; the one held here stays as it is.")}, Middle: d.Homeward(),
	}.Leaf(from)
}

// mostOnPage is how many ingredients stand on the page of a recipe; more have a page of their own.
const mostOnPage = 8

// Recipe is the page of a recipe of the reader's own.
func (d *Diary) Recipe(e record.Entry) leaves.Leaf {
	const low, most, howLow, howMost = 190, 230, 330, 640
	sort := d.SortOf(e.Sort)
	name, _ := sort.Field(Name)
	how, _ := sort.Field(How)
	rows := d.Ingredients(e)
	if len(rows) > mostOnPage {
		rows = []leaves.Asked{{Label: "What goes in", Value: Count(len(rows), "thing", "things"), Act: leaves.To(d.Link(LinesView, e.No, ""))}}
	}
	left := []leaves.Block{d.Pen(e, name, low, most), leaves.Lines{Title: tapLine, Rows: append(rows, d.Asked(e, sort.Some(Pieces)...)...)}}
	left = append(left, InAll(e)...)
	right := []leaves.Block{d.Pen(e, how, howLow, howMost)}
	var see []leaves.Button
	if h, begun := d.Recipes.held(e.Facts[FromHeld]); begun {
		right = append(right, Said("Begun from "+h.Name+", "+h.Under+"."))
		label := h.Name
		if label == d.Called(e) { // else nobody could tell the two apart
			label = "The one held here"
		}
		see = append(see, way(label, h.Link))
	}
	foot := []leaves.Button{d.Adding(e)}
	if len(e.Lines) > 0 {
		see = append(see, way("What it costs", d.Link(CostView, e.No, "")), way("Make more or less", d.Link(ScaleView, e.No, "0")))
		foot = append(foot, d.Making(e))
	}
	if see = append(see, d.Recipes.See...); len(see) > 0 {
		right = append(right, leaves.See{Ways: see})
	}
	return TwoAcross(d.Of(e, sort.Title, append(foot, d.Deleting(e)...)...), 1, left, right)
}

// Making begins a batch with the recipe as it is today: the recipe may change, the batch keeps this one. What
// the pen wrote since the page was drawn is in it.
func (d *Diary) Making(e record.Entry) leaves.Button {
	return leaves.Button{Label: "Make a batch", Act: leaves.Write(func() leaves.Link {
		e, _ := d.Numbered(e.No)
		batch := record.Entry{Sort: d.Recipes.Batch, Lines: e.Lines}.Writing(Name, e.Words[Name]).With(Pieces, e.Facts[Pieces]).Linked(OfRecipe, e.No)
		return d.Page(d.Add(d.Recipes.Begun(batch)))
	})}
}

// scaled is a recipe so many times over, with what is weighed in grams and the rest as it is measured.
func scaled(e record.Entry, by kitchen.Times) record.Entry {
	for no, i := range e.Lines {
		if g, weighs := record.Known(i.Grams); weighs {
			i.Grams = short(tenths(g * float64(by.Over) / float64(by.Under)))
		} else if made, can := kitchen.Made(i.Name, by); can {
			i.Name = made
		}
		e = e.Holding(no, i)
	}
	return e
}

// brief is a name as a table has it: its first words, as many as go in so many letters.
func brief(name string) string {
	const most = 40
	if utf8.RuneCountInString(name) <= most {
		return name
	}
	cut := string([]rune(name)[:most])
	if at := strings.LastIndex(cut, " "); at > 0 {
		cut = cut[:at]
	}
	return strings.TrimRight(cut, " ,") + "…"
}

// scale is a recipe made more or less. Which one is offered is in its place.
func (d *Diary) scale(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	const rowsEach, low, most = 7, 60, 96
	which, err := strconv.Atoi(at.With)
	if err != nil || which < 0 || which >= len(kitchen.Batches) || len(e.Lines) == 0 {
		return leaves.Leaf{}, false
	}
	by := kitchen.Batches[which]
	now := scaled(e, by)
	ways := leaves.Choices{Title: "How many times over?", Across: len(kitchen.Batches)}
	for i, t := range kitchen.Batches {
		of := way(t.String(), d.Link(ScaleView, e.No, strconv.Itoa(i)))
		if of.On = i == which; of.On {
			of.Act = leaves.Act{}
		}
		ways.Of = append(ways.Of, of)
	}
	table := leaves.Table{Heads: []string{"As you wrote it", "Now"}, Shares: []float64{3, 2}, Low: low, Most: most}
	part := leaves.PartOf(len(e.Lines), rowsEach, at.From)
	for no := part.From; no < part.To; no++ {
		was, is := e.Lines[no], now.Lines[no]
		row := []string{brief(thing(was)), brief(thing(is))}
		if was.Grams != "" {
			row = []string{brief(thing(was)) + ", " + Weighed(was.Grams), Weighed(is.Grams)}
		} else if was.Name == is.Name {
			row[1] = "as you wrote it"
		}
		table.Rows = append(table.Rows, row)
	}
	out := d.Leaf("Make more or less", "Worked out on the tablet from what you wrote.", back(d.Page(e)), leaves.Button{Label: "Keep it as another " + d.SortOf(d.Recipes.Sort).One, Act: leaves.Write(func() leaves.Link {
		of := now.With(Pieces, "")
		return d.Page(d.Add(of.Writing(Name, ink.Words{Typed: d.Called(e) + ", " + by.String() + " times"})))
	})})
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: rowsEach, Tall: rowsEach}
	return TwoAcross(out, 1, []leaves.Block{ways, Said("Amounts grow evenly. " + cmp.Or(d.Recipes.Fixed, "Times, temperatures and pans") + " do not grow with them.")}, []leaves.Block{table}), true
}
