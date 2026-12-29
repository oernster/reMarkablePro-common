package diary

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// The pages of what goes in: one ingredient, all of them for an entry whose own page does not list them and
// what they cost.
const (
	LineView  = "line"
	LinesView = "lines"
	CostView  = "cost"
)

// The parts of an ingredient that are entered.
const (
	partName  = "name"
	partGrams = "grams"
	partPrice = "price"
)

// beforeLine starts a slot that is a part of an ingredient: "line/2/grams".
const beforeLine = "line/"

func lineSlot(no int, part string) string { return beforeLine + strconv.Itoa(no) + "/" + part }

// cutLine is the ingredient and the part that a slot names; false for a field.
func cutLine(slot string) (no int, part string, is bool) {
	of, is := strings.CutPrefix(slot, beforeLine)
	if !is {
		return 0, "", false
	}
	number, part, _ := strings.Cut(of, "/")
	no, err := strconv.Atoi(number)
	return no, part, err == nil && no >= 0
}

// line is an ingredient by its place; one with nothing in it for a new one.
func line(e record.Entry, no int) record.Ingredient {
	if no < len(e.Lines) {
		return e.Lines[no]
	}
	return record.Ingredient{}
}

// lineAt is where a part of an ingredient stands: its price among the costs, the rest on a page of its own.
// One that is not there any more leads to those that are.
func (d *Diary) lineAt(e record.Entry, no int, part string) leaves.Link {
	switch {
	case part == partPrice:
		return d.Link(CostView, e.No, "")
	case no >= len(e.Lines):
		return d.lines(e)
	}
	return d.Link(LineView, e.No, strconv.Itoa(no))
}

// lines is where all the ingredients of an entry are.
func (d *Diary) lines(e record.Entry) leaves.Link {
	if e.Sort == d.Recipes.Sort {
		return d.Page(e)
	}
	return d.Link(LinesView, e.No, "")
}

// The limits of a weight in grams and of a price.
const (
	mostGrams = 100000
	mostPrice = 1000000
)

// asFigure is a part of an ingredient as a field, so that one rule holds for every figure.
func asFigure(part string) record.Field {
	if part == partGrams {
		return record.Field{Kind: record.Figure, Most: mostGrams}
	}
	return record.Field{Kind: record.Figure, Most: mostPrice}
}

// ofLine is a part of an ingredient as the keys enter it.
func (d *Diary) ofLine(e record.Entry, no int, part string) blank {
	was := line(e, no)
	holding := func(set func(*record.Ingredient)) record.Entry {
		now := was
		set(&now)
		return e.Holding(no, now)
	}
	if part == partName {
		return blank{label: "What goes in", now: was.Name, put: func(s string) (record.Entry, bool) {
			return holding(func(i *record.Ingredient) { i.Name = s }), true
		}}
	}
	f := asFigure(part)
	out := blank{label: thing(was) + ", grams", limits: limits(f), now: was.Grams}
	if part == partPrice {
		out.label, out.now = thing(was)+", the price of a kilogram", was.Price
	}
	out.put = func(s string) (record.Entry, bool) {
		v, takes := f.Takes(s)
		return holding(func(i *record.Ingredient) {
			if part == partPrice {
				i.Price = v
			} else {
				i.Grams = v
			}
		}), takes || s == ""
	}
	return out
}

// Weighed is a weight as a page has it; empty for none.
func Weighed(grams string) string {
	if grams == "" {
		return ""
	}
	return grams + " g"
}

// Grams is a sum of weights in words, with a comma before each three of its figures.
func Grams(sum float64) string {
	const three = 3
	s := short(tenths(sum))
	whole, _, _ := strings.Cut(s, ".")
	for at := len(whole) - three; at > 0; at -= three {
		s = s[:at] + "," + s[at:]
	}
	return s + " g"
}

// tenths is a figure to one place after the point.
func tenths(v float64) float64 {
	const ten = 10
	return math.Round(v*ten) / ten
}

// linesEach is how many ingredients stand on a page of them.
const linesEach = 12

// Ingredients are those of an entry as lines, each of which a tap changes.
func (d *Diary) Ingredients(e record.Entry) (out []leaves.Asked) {
	for no, i := range e.Lines {
		out = append(out, leaves.Asked{Label: thing(i), Value: Weighed(i.Grams), Act: leaves.To(d.Link(LineView, e.No, strconv.Itoa(no)))})
	}
	return out
}

// InAll is the weight of all that goes in; what has none is named.
func InAll(e record.Entry) []leaves.Block {
	t := e.Weight()
	if len(e.Lines) == len(t.Missing) {
		return nil
	}
	out := []leaves.Block{leaves.Big{Label: "In all", Value: Grams(t.Sum), Fill: leaves.Yellow}}
	if !t.Whole() {
		out = append(out, Said("Not counted: "+Count(len(t.Missing), "thing", "things")+" with no weight yet."))
	}
	return out
}

// SaysLines are the ingredients in a sentence; more than stand on a page are counted.
func SaysLines(e record.Entry) string {
	if len(e.Lines) > mostOnPage {
		return Count(len(e.Lines), "thing", "things") + " went in."
	}
	var of []string
	for _, i := range e.Lines {
		name := i.Called()
		if i.Form != "" {
			name += ", " + i.Form + ","
		}
		of = append(of, strings.TrimSuffix(strings.TrimSpace(name+" "+Weighed(i.Grams)), ","))
	}
	return strings.Join(of, ", ") + "."
}

// Adding is the button that adds an ingredient.
func (d *Diary) Adding(e record.Entry) leaves.Button {
	return way("Add an ingredient", d.Link(TypeView, e.No, lineSlot(len(e.Lines), partName)))
}

// line is the page of one ingredient.
func (d *Diary) line(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	no, err := strconv.Atoi(at.With)
	if err != nil || no < 0 || no >= len(e.Lines) {
		return leaves.Leaf{}, false
	}
	i := e.Lines[no]
	ask := func(label, value, view, part string) leaves.Asked {
		return leaves.Asked{Label: label, Value: value, Act: leaves.To(d.Link(view, e.No, lineSlot(no, part)))}
	}
	out := d.Leaf("What goes in", "", leaves.Button{},
		leaves.Button{Label: "Take it out", Act: leaves.Write(func() leaves.Link {
			now := e.Holding(no, record.Ingredient{})
			return d.Change(now, d.lines(now))
		})}, way("Done", d.lines(e)))
	return Both(out, leaves.Name{Name: thing(i)}, leaves.Lines{Title: tapLine, Rows: []leaves.Asked{
		ask("What it is", i.Name, TypeView, partName), ask("How much", Weighed(i.Grams), FigureView, partGrams), ask("The price of a kilogram", i.Price, FigureView, partPrice),
	}}, Said("A recipe printed in cups is copied in cups. Weigh yours and write the grams in: nothing is turned into grams for you.")), true
}

const tapLine = "Tap a line to change it"

// allLines is the page of what went into an entry whose own page does not list it.
func (d *Diary) allLines(e record.Entry, from int) leaves.Leaf {
	out := d.Leaf("What went in", "", back(d.Page(e)), d.Adding(e))
	if len(e.Lines) == 0 {
		return Both(out, leaves.Name{Name: "Nothing written down yet"}, Said("Add what went in one by one. A "+d.SortOf(d.Recipes.Batch).One+" made from a "+d.SortOf(d.Recipes.Sort).One+" of yours has them all from the start."))
	}
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: linesEach, Tall: linesEach}
	part := leaves.PartOf(len(e.Lines), linesEach, from)
	return Both(out, append([]leaves.Block{leaves.Lines{Title: tapLine, Rows: d.Ingredients(e)[part.From:part.To]}}, InAll(e)...)...)
}

// back is the way back to the page of an entry.
func back(to leaves.Link) leaves.Button { return way("Back to it", to) }

// The places after the point of a sum of money and of what one piece costs.
const (
	inAll    = 2
	aPiece   = 2
	fraction = 3 // of a piece that costs less than a tenth
	tenth    = .1
)

func money(v float64, places int) string { return strconv.FormatFloat(v, 'f', places, 64) }

// cost is the page of what an entry cost: what has no price is named.
func (d *Diary) cost(e record.Entry, from int) (leaves.Leaf, bool) {
	if len(e.Lines) == 0 {
		return leaves.Leaf{}, false
	}
	rows := leaves.Lines{Title: "Tap a line to set its price a kilogram"}
	for no, i := range e.Lines {
		row := leaves.Asked{Label: thing(i), Value: "price not known", Act: leaves.To(d.Link(FigureView, e.No, lineSlot(no, partPrice)))}
		if g := Weighed(i.Grams); g != "" {
			row.Label += ", " + g
		} else {
			row.Value = "weight not known"
			row.Act = leaves.To(d.Link(FigureView, e.No, lineSlot(no, partGrams)))
		}
		if c, known := i.Cost(); known {
			p, _ := record.Known(i.Price)
			row.Value = money(p, inAll) + " a kg: " + money(c, inAll)
		}
		rows.Rows = append(rows.Rows, row)
	}
	_, many := d.pieces()
	foot := []leaves.Button{way(capital(many), d.Link(FigureView, e.No, Pieces))}
	if slices.ContainsFunc(e.Lines, func(i record.Ingredient) bool { return i.Price != "" }) {
		foot = append(foot, leaves.Button{Label: "Clear the prices", Act: leaves.Write(func() leaves.Link { return d.Change(e.Unpriced(), d.Link(CostView, e.No, "")) })})
	}
	out := d.Leaf("What it cost", "", back(d.Page(e)), foot...)
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: linesEach, Tall: linesEach}
	part := leaves.PartOf(len(e.Lines), linesEach, from)
	rows.Rows = rows.Rows[part.From:part.To]
	return TwoAcross(out, 1.3, []leaves.Block{rows}, append(d.sums(e),
		Said("Prices are in your own money, as you wrote them. A tap on a line sets its price."))), true
}

// namedMost is how many things that are missing from a sum are named; more are counted.
const namedMost = 2

// mostMissing is how long their names may be in all to stand there.
const mostMissing = 44

// unknown is what keeps some of an entry out of its sum.
func unknown(e record.Entry) string {
	var price, weight bool
	for _, i := range e.Lines {
		if _, known := i.Cost(); !known {
			weighed := Weighed(i.Grams) != ""
			price, weight = price || weighed, weight || !weighed
		}
	}
	switch {
	case price && weight:
		return "The price or the weight"
	case weight:
		return "The weight"
	}
	return "The price"
}

// pieces are what one and several of what a batch makes are called.
func (d *Diary) pieces() (one, many string) {
	return cmp.Or(d.Recipes.Piece, "piece"), cmp.Or(d.Recipes.Many, "pieces")
}

// notWorked stands for what one piece cost while something of the sum is missing.
const notWorked = "not worked out"

// sums are what all of an entry and one piece of it cost.
func (d *Diary) sums(e record.Entry) (out []leaves.Block) {
	t := e.Cost()
	if len(t.Missing) == len(e.Lines) {
		return []leaves.Block{Loud("No price is known yet, so nothing can be added up.")}
	}
	missing := make([]string, len(t.Missing))
	for i, name := range t.Missing {
		missing[i] = strings.ToLower(name)
	}
	all := "The " + d.SortOf(d.Recipes.Batch).One
	label, lack := all, leaves.Joined(missing)
	if len(missing) > namedMost || utf8.RuneCountInString(lack) > mostMissing {
		lack = Count(len(missing), "thing", "things")
	}
	if !t.Whole() {
		label += ", without " + lack
	}
	out = append(out, leaves.Big{Label: label, Value: money(t.Sum, inAll), Fill: leaves.Yellow})
	if n, known := record.Known(e.Facts[Pieces]); known && n > 0 {
		each, places := t.Sum/n, aPiece
		if each < tenth {
			places = fraction
		}
		one, many := d.pieces()
		of := leaves.Big{Label: "One " + one, Value: money(each, places), Fill: leaves.Cyan}
		if n > 1 {
			of.Label = "One of " + Count(int(n), one, many)
		}
		if !t.Whole() {
			of.Value, of.Fill = notWorked, leaves.White
		}
		out = append(out, of)
	}
	if !t.Whole() {
		out = append(out, Loud(unknown(e)+" of "+lack+" is not known, so "+strings.ToLower(all)+" cost more than this."))
	}
	return out
}
