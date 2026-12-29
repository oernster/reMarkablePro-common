package record

import (
	"cmp"
	"math"
	"slices"
	"strconv"
)

// gramsToKilogram is how many grams a kilogram is.
const gramsToKilogram = 1000

// Ingredient is what goes in: Grams and Price, a kilogram, as they were entered; empty where they are not
// known. One copied from a recipe that has it in cups is named with its cups. Form is whether it is whole, ground or
// the like, where an app asks for it.
type Ingredient struct {
	Name, Grams, Price string
	Form               string `json:",omitempty"`
}

// Known is a figure as it was entered; false for none and for one without an end, which a file may hold.
func Known(entered string) (float64, bool) {
	v, err := strconv.ParseFloat(entered, 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}
	return v, true
}

// Cost is what so much of it cost; false where its weight or its price is not known.
func (i Ingredient) Cost() (float64, bool) {
	grams, weighed := Known(i.Grams)
	price, priced := Known(i.Price)
	return grams / gramsToKilogram * price, weighed && priced
}

// Unnamed stands for the name of an ingredient that was weighed or priced and never named.
const Unnamed = "something unnamed"

// Called is its name, else what stands for one.
func (i Ingredient) Called() string { return cmp.Or(i.Name, Unnamed) }

// Blank says that nothing of it was entered.
func (i Ingredient) Blank() bool { return i == Ingredient{} }

// Holding is e with an ingredient at a place, which may be the one after the last. One with nothing in it is
// taken out.
func (e Entry) Holding(at int, of Ingredient) Entry {
	e.Lines = slices.Clone(e.Lines)
	switch {
	case at >= len(e.Lines) && !of.Blank():
		e.Lines = append(e.Lines, of)
	case at < len(e.Lines) && of.Blank():
		e.Lines = slices.Delete(e.Lines, at, at+1)
	case at < len(e.Lines):
		e.Lines[at] = of
	}
	return e
}

// Total is a sum with the names of what is missing from it.
type Total struct {
	Sum     float64
	Missing []string
}

// Whole says that nothing is missing.
func (t Total) Whole() bool { return len(t.Missing) == 0 }

func (e Entry) total(of func(Ingredient) (float64, bool)) (t Total) {
	for _, i := range e.Lines {
		if v, known := of(i); known {
			t.Sum += v
		} else {
			t.Missing = append(t.Missing, i.Called())
		}
	}
	return t
}

// Weight is the grams of all that goes in, Cost what all of it cost.
func (e Entry) Weight() Total {
	return e.total(func(i Ingredient) (float64, bool) { return Known(i.Grams) })
}
func (e Entry) Cost() Total { return e.total(Ingredient.Cost) }

// Unpriced is e with no price on any ingredient.
func (e Entry) Unpriced() Entry {
	e.Lines = slices.Clone(e.Lines)
	for i := range e.Lines {
		e.Lines[i].Price = ""
	}
	return e
}
