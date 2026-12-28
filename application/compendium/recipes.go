package compendium

import (
	"slices"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/told"
)

// RecipeRows are recipes as rows of a list.
func (p Pages) RecipeRows(all []*almanac.Recipe) (out []leaves.Item) {
	for _, r := range all {
		out = append(out, leaves.Item{Name: r.Name, Under: r.Book, End: when(*r), Act: p.Act(told.Ref(almanac.RecipeSort + "/" + r.ID))})
	}
	return out
}

// Warned are the warnings of some IDs as blocks.
func (p Pages) Warned(ids ...string) (out []leaves.Block) {
	for _, w := range p.warnings(ids...) {
		out = append(out, w)
	}
	return out
}

func (p Pages) warnings(ids ...string) (out []leaves.Warn) {
	for _, id := range ids {
		if w := p.Of.Warnings.One(id); w != nil {
			whose := w.Must
			if whose == "" {
				whose = w.From.Name
			}
			out = append(out, leaves.Warn{Title: w.Title, Words: joined(w.Words, " "), Whose: joined(some(whose, capital(w.Seen)), ". ")})
		}
	}
	return out
}

// bookOf is what a recipe is from: its book, with the year where one is known.
func bookOf(r *almanac.Recipe) [][2]string {
	out := [][2]string{{"From", r.Book}}
	if r.Year > 0 {
		out = append(out, [2]string{"Year", when(*r)})
	}
	return out
}

func once1(all [][2]string, one [2]string) [][2]string {
	for _, f := range all {
		if f == one {
			return all
		}
	}
	return append(all, one)
}

// Scales are the recipes that can be made more or less: those of which at least one amount is a number.
func (p Pages) Scales() []*almanac.Recipe {
	return p.Of.Recipes.Where(func(r *almanac.Recipe) bool {
		return slices.ContainsFunc(r.Amounts, kitchen.Counts)
	})
}

func counted(n int, what string) string { return strconv.Itoa(n) + " " + what }
