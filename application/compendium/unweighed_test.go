package compendium_test

import (
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/larder"
)

// unweighed is an app without foods: its laboratory has nothing by weight, only a recipe made more or less
// and the temperature. A recipe with many amounts takes more than a page of the first.
type unweighed struct{ *larder.Book }

const (
	manyAmounts  = 24
	onWide, tall = 10, 14
)

func without() unweighed {
	b := larder.New()
	b.Lab.Offered, b.Lab.AtOnce = nil, [2]int{onWide, tall}
	many := b.Pages.Of.Recipes.One("many")
	many.Amounts = nil
	for i := range manyAmounts {
		many.Amounts = append(many.Amounts, strconv.Itoa(i+1)+" cups of sugar")
	}
	return unweighed{b}
}

// Entries are those of the pages that are left.
func (u unweighed) Entries(of leaves.Subject) []leaves.Entry {
	if of == larder.Laboratory {
		return leaves.PagesOf(u, of, compendium.TimesView, compendium.WarmthView)
	}
	return u.Book.Entries(of)
}

func (u unweighed) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	if at.Subject == larder.Laboratory && at.View == "" {
		of, has := u.Book.Leaf(leaves.At(at.Subject, compendium.WarmthView, ""), set)
		of.Middle = leaves.Button{} // it is the subject's first page itself
		return of, has
	}
	return u.Book.Leaf(at, set)
}

// Without foods no page speaks of a weight and no button leads to one.
func TestALaboratoryWithoutFoods(t *testing.T) {
	t.Parallel()
	b := without()
	for _, view := range []string{compendium.ScalerView, compendium.MixView, compendium.PartsView, compendium.FoodsView} {
		at := leaves.At(larder.Laboratory, view, compendium.ScalerView)
		at.With = "0"
		if _, has := b.Leaf(at, nil); has {
			t.Errorf("there is a page of %q", view)
		}
	}
	for dial := range b.Rack() {
		if strings.HasPrefix(dial, compendium.MixView) {
			t.Errorf("there is a dial %q", dial)
		}
	}
	if set := b.Settled(dials.Set{"times.over": 2}, "times.over"); len(set) != 1 {
		t.Errorf("a dial changed others: %v", set)
	}
	of, _ := b.Leaf(leaves.At(larder.Laboratory, compendium.TimesView, ""), nil)
	for _, f := range of.Foot {
		if f.Label == "By weight" {
			t.Error("a button leads to what is by weight")
		}
	}
}

// Its pages all hold their words and are all there; what a dial sets is followed alone.
func TestEveryPageWithoutFoods(t *testing.T) {
	leafkit.Crawl{Book: without(), Name: "Larder", Motto: "For the tests", Kinds: []string{compendium.Sourced, compendium.WorkedOut, compendium.Schematic}, Least: 30, Single: true}.Everywhere(t)
}

func TestEveryPageWithoutFoodsIsThere(t *testing.T) {
	leafkit.Walk{Book: without(), Least: 30, Single: true}.Everywhere(t)
}

// Every amount of a long recipe is told once: over the pages of the scaler; on the page of the recipe
// in two columns of a wide page that one does not hold.
func TestManyAmounts(t *testing.T) {
	t.Parallel()
	b := without()
	more, can := b.Lab.Times("many")
	if !can {
		t.Fatal("it cannot be made more")
	}
	set := dials.Set{more.Act.Sets[0].Dial: more.Act.Sets[0].To}
	seen := map[string]int{}
	for from := 0; from < manyAmounts; from += onWide {
		at := more.Act.Link
		at.From = from
		of, _ := b.Leaf(at, set)
		if of.Listing != (leaves.Listing{Rows: manyAmounts, Wide: onWide, Tall: tall}) {
			t.Fatalf("its list is %+v", of.Listing)
		}
		for _, one := range of.Wide[1].Blocks {
			if table, is := one.(leaves.Table); is {
				for _, r := range table.Rows {
					seen[r[0]]++
				}
			}
		}
	}
	for _, a := range b.Pages.Of.Recipes.One("many").Amounts {
		if seen[a] != 1 {
			t.Errorf("%s is told %d times", a, seen[a])
		}
	}
	of, _ := b.Leaf(leaves.At(larder.Workshop, larder.RecipeView, "many"), nil)
	for _, one := range of.Wide[0].Blocks {
		if goes, is := one.(leaves.Items); is && (goes.Across != 2 || len(goes.Rows) != manyAmounts) {
			t.Errorf("%d amounts in %d columns", len(goes.Rows), goes.Across)
		}
	}
}
