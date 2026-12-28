package compendium

import (
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/told"
)

// MostParts is how many foods a mix may have.
const MostParts = 6

const (
	mostGrams = 10_000
	leastWant = 1
)

// ByWeight is how far a tap goes with a mass in grams.
var ByWeight = [][2]int{{20, 1}, {100, 5}, {500, 10}, {2000, 50}, {mostGrams, 250}}

// Grams writes a mass.
var Grams = leaves.With("g")

// Start is a food with its mass at the first start.
type Start struct {
	Food  string
	Grams int
}

// parts are the foods of an experiment, each with a dial for which it is and one for its mass. of names
// its dials.
type parts struct {
	of    string
	foods []*almanac.Food
	start []Start
}

func (p parts) count() string       { return p.of + ".parts" }
func (p parts) food(n int) string   { return p.of + ".food." + strconv.Itoa(n) }
func (p parts) weight(n int) string { return p.of + ".grams." + strconv.Itoa(n) }

func (p parts) names() []string {
	out := []string{p.count()}
	for n := range MostParts {
		out = append(out, p.food(n), p.weight(n))
	}
	return out
}

func (p parts) rack(r dials.Rack) {
	one := [][2]int{{MostParts, 1}}
	r[p.count()] = dials.Dial{Least: 1, First: len(p.start), Most: MostParts, Per: 1, Taps: one}
	for n := range MostParts {
		first, grams := n%len(p.foods), 0
		if n < len(p.start) {
			grams = p.start[n].Grams
			for i, f := range p.foods {
				if f.ID == p.start[n].Food {
					first = i
				}
			}
		}
		r[p.food(n)] = dials.Dial{First: first, Most: len(p.foods) - 1, Per: 1, Taps: [][2]int{{len(p.foods), 1}}}
		r[p.weight(n)] = dials.Dial{First: grams, Most: mostGrams, Per: 1, Taps: ByWeight}
	}
}

// in are the parts as they are set.
func (p parts) in(d leaves.Reckoner) (out []kitchen.Part) {
	for n := range d.At(p.count()) {
		out = append(out, kitchen.Part{Food: p.foods[d.At(p.food(n))], Grams: d.In(p.weight(n))})
	}
	return out
}

func masses(of []kitchen.Part) (out []float64) {
	for _, p := range of {
		out = append(out, p.Grams)
	}
	return out
}

// settled keeps the parts from weighing nothing in all: the first of them is a gram then.
func (p parts) settled(r dials.Rack, s dials.Set) dials.Set {
	if kitchen.Sum(masses(p.in(leaves.Reckoner{Rack: r, Set: s}))) > 0 {
		return s
	}
	return r.With(s, p.weight(0), 1)
}

// pairs are settings two to a row.
func pairs(of []leaves.Setting) (out [][]leaves.Setting) {
	for i := 0; i < len(of); i += 2 {
		out = append(out, of[i:min(i+2, len(of))])
	}
	return out
}

func (p parts) settings(d leaves.Reckoner) (out []leaves.Setting) {
	for n, part := range p.in(d) {
		out = append(out, d.Setting(p.weight(n), part.Food.Name, Grams))
	}
	return out
}

// foot are the buttons that change which parts there are: back is the experiment's place.
func (p parts) foot(d leaves.Reckoner, l *Laboratory, view string) []leaves.Button {
	n := d.At(p.count())
	out := []leaves.Button{}
	if n < MostParts {
		out = append(out, leaves.Button{Label: "Add a part", Act: leaves.To(l.at(FoodsView, view, n), leaves.Preset{Dial: p.count(), To: n + 1})})
	}
	if n > 1 {
		out = append(out, leaves.Button{Label: "Take the last away", Act: leaves.Put(leaves.Preset{Dial: p.count(), To: n - 1})})
	}
	return append(out, leaves.Button{Label: "Change a food", Act: leaves.To(l.at(PartsView, view, 0))}, leaves.Button{Label: StartAgain, Act: leaves.Reset(p.names()...)})
}

// which is the page that asks which part is to be another food.
func (p parts) which(d leaves.Reckoner, l *Laboratory, view string) leaves.Leaf {
	out := List{Title: "Change a food", Kind: WorkedOut, Credit: l.Foods, Middle: l.back(view)}
	for n, part := range p.in(d) {
		out.Rows = append(out.Rows, leaves.Item{Before: strconv.Itoa(n + 1), Name: part.Food.Name, End: Grams(part.Grams), Act: leaves.To(l.at(FoodsView, view, n))})
	}
	out.First = numberWide
	return out.Leaf(0)
}

// list is the page that a food is chosen on for the part n.
func (p parts) list(d leaves.Reckoner, l *Laboratory, view string, n, from int) leaves.Leaf {
	out := List{Title: "Choose a food", Kind: WorkedOut, Credit: l.Foods, Middle: l.back(view)}
	for i, f := range p.foods {
		row := leaves.Item{Name: f.Name, Act: leaves.To(leaves.At(l.Subject, view, ""), leaves.Preset{Dial: p.food(n), To: i})}
		if i == d.At(p.food(n)) {
			row.End = "chosen"
		}
		out.Rows = append(out.Rows, row)
	}
	return out.Leaf(from)
}

const numberWide = 60

// Foods are those of the almanac by their IDs, in that order; one there is not is left out.
func (p Pages) Foods(ids ...string) (out []*almanac.Food) {
	for _, id := range ids {
		if f := p.Of.Foods.One(id); f != nil {
			out = append(out, f)
		}
	}
	return out
}

// Around are the ways that stand under an experiment.
type Around struct {
	Says []string
	See  []told.Ref
}
