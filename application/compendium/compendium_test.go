package compendium_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/larder"
)

// Every page holds its words in both layouts and leads somewhere.
func TestEveryPage(t *testing.T) {
	leafkit.Crawl{Book: larder.New(), Name: "Larder", Motto: "For the tests", Kinds: []string{compendium.Sourced, compendium.WorkedOut, compendium.Schematic}, Least: 60, Fronts: larder.New().Fronts()}.Everywhere(t)
}

func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: larder.New(), Least: 60}.Everywhere(t)
}

func page(t *testing.T, b *larder.Book, at leaves.Link, set dials.Set) leaves.Leaf {
	t.Helper()
	of, has := b.Leaf(at, set)
	if !has {
		t.Fatalf("there is no page %+v", at)
	}
	return of
}

// said is every word of the blocks of a leaf that a test asks for.
func said(of leaves.Leaf) string {
	var out []string
	for _, b := range of.Tall {
		switch b := b.(type) {
		case leaves.Table:
			for _, r := range b.Rows {
				out = append(out, r...)
			}
		case leaves.Big:
			out = append(out, b.Label, b.Value)
		case leaves.Key:
			for _, r := range b.Rows {
				out = append(out, r.Words+" "+r.End)
			}
		case leaves.Items:
			for _, r := range b.Rows {
				out = append(out, r.Name)
			}
		case leaves.Facts:
			for _, r := range b.Rows {
				out = append(out, r[0]+": "+r[1])
			}
		case leaves.Note:
			out = append(out, b.Words)
		case leaves.Warn:
			out = append(out, b.Title)
		case leaves.See:
			for _, w := range b.Ways {
				out = append(out, "see "+w.Label)
			}
		}
	}
	return strings.Join(out, "; ")
}

func holds(t *testing.T, of leaves.Leaf, want ...string) {
	t.Helper()
	all := said(of)
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("%s: %q does not say %q", of.Title, all, w)
		}
	}
}

// A page leads only to what there is; a list has its things in order.
func TestThePageOfAThing(t *testing.T) {
	t.Parallel()
	b := larder.New()
	of := page(t, b, leaves.At(larder.Sweets, larder.SweetView, "toffee"), nil)
	holds(t, of, "see Fudge", "see Toffee, the page", "see Through time", "see Moment 1", "see A pan", "see Fudge in cups", "Class: boiled")
	if n := strings.Count(said(of), "see "); n != 6 {
		t.Errorf("it leads to %d others: %s", n, said(of))
	}
	if of.Article != "Toffee" || of.Before.Does() || !of.After.Does() || !strings.Contains(of.Credit, "Wikipedia, CC BY-SA 4.0; A dictionary") {
		t.Errorf("its page is %+v", of)
	}
	if b.Pages.Act("sweet/none").Does() {
		t.Error("nothing has a page")
	}
	if got := compendium.Tellers([]cited.Words{{From: cited.Source{Name: "A friend"}}}); got != "A friend" {
		t.Errorf("a source without a licence is told as %q", got)
	}
}

// Every one with a photograph and words has its day; there may be none.
func TestTheThingOfTheDay(t *testing.T) {
	t.Parallel()
	b := larder.New()
	seen := map[string]bool{}
	for day := range 2 {
		_, of := b.Pages.Daily(dates.Date{Year: 2026, Month: 1, Day: 1 + day}, larder.Sweet)
		seen[of.ID] = true
	}
	if len(seen) != 2 {
		t.Errorf("two days have %v", seen)
	}
	if ref, of := b.Pages.Daily(dates.Date{Year: 2026, Month: 1, Day: 1}, "nothing"); ref != "" || of != nil {
		t.Error("nothing has a day")
	}
}

func TestThePagesThereAreNot(t *testing.T) {
	t.Parallel()
	b := larder.New()
	for _, at := range []leaves.Link{
		leaves.At(larder.History, compendium.MomentView, "none"), leaves.At(larder.History, compendium.PersonView, "none"), leaves.At(larder.History, compendium.PatentView, "none"), leaves.At(larder.History, "none", ""),
		b.History.OfKind("none"), leaves.At(larder.Workshop, larder.RecipeView, "none"), leaves.At(larder.Laboratory, compendium.PartsView, "none"), leaves.At(larder.Laboratory, compendium.FoodsView, compendium.MixView), leaves.At(larder.Laboratory, "none", ""),
	} {
		if _, has := b.Leaf(at, nil); has {
			t.Errorf("there is a page %+v", at)
		}
	}
	none := compendium.History{Pages: compendium.Pages{Of: almanac.New(almanac.Held{})}}
	if _, has := none.Opened().Leaf(leaves.At(1, compendium.PatentsView, "")); has {
		t.Error("there is a list of no patents")
	}
}

// People stand in the order they lived, those whose years are not known last.
func TestTheHistory(t *testing.T) {
	t.Parallel()
	b := larder.New()
	all := said(page(t, b, leaves.At(larder.History, compendium.PeopleView, ""), nil))
	if all != "An Early Cook; A Late Cook; A Cook of whom little is known" {
		t.Errorf("the people are %q", all)
	}
	holds(t, page(t, b, leaves.At(larder.History, compendium.MomentView, "m1"), nil), "Contested: by another book", "see A Late Cook", "Moment 4")
	if of := page(t, b, b.History.OfKind("alone"), nil); of.Title != "History: alone" || said(of) != "see Moment 3; Moment 3" {
		t.Errorf("one kind alone is %q, %q", of.Title, said(of))
	}
}

// A recipe has its warnings, its heat in both scales and says when it is shown as history.
func TestARecipe(t *testing.T) {
	t.Parallel()
	b := larder.New()
	holds(t, page(t, b, leaves.At(larder.Workshop, larder.RecipeView, "cups"), nil), "Hot sugar", "238 °F is 114 °C", "From: A cook book")
	of := page(t, b, leaves.At(larder.Workshop, larder.RecipeView, "old"), nil)
	holds(t, of, compendium.AsHistory, "Year: 1891", "Page: 12")
	if of.Listing.Rows < 2 {
		t.Error("a long recipe takes one page")
	}
	undated := page(t, b, leaves.At(larder.Workshop, larder.RecipeView, "undated"), nil)
	holds(t, undated, compendium.AsHistory, "From: ")
	if strings.Contains(said(undated), "Year") {
		t.Errorf("%q speaks of a year nobody knows", said(undated))
	}
	if got := b.Pages.Scales(); len(got) != 4 {
		t.Errorf("%d recipes can be made more", len(got))
	}
	if _, can := b.Lab.Times("old"); can {
		t.Error("a recipe with no amounts can be made more")
	}
}

func lab(t *testing.T, view string, turned string, v int) leaves.Leaf {
	b := larder.New()
	set := dials.Set{}
	if turned != "" {
		set = b.Settled(b.Rack().With(set, turned, v), turned)
	}
	return page(t, b, leaves.At(larder.Laboratory, view, ""), set)
}

func TestTheExperiments(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, compendium.ScalerView, "", 0), "2.5 times over; 1,500 g")
	holds(t, lab(t, compendium.TimesView, "", 0), "2 cups of sugar; 3 cups of sugar", "butter the size of a walnut; as printed")
	holds(t, lab(t, compendium.MixView, "", 0), "sugars 75%", "fat 10%", "the rest 0%", "not known 15%")
	holds(t, lab(t, compendium.WarmthView, "", 0), "Fahrenheit; 237.2 °F", "Kelvin; 387.15 K")
	holds(t, lab(t, compendium.WarmthView, "warmth.fahrenheit", 21200), "Kelvin; 373.15 K", "Fahrenheit; 212 °F")
	holds(t, lab(t, compendium.WarmthView, "warmth.celsius", -27315), "Kelvin; 0 K")
}

// A mix always weighs something, whatever is taken away.
func TestAMixIsNeverNothing(t *testing.T) {
	t.Parallel()
	b := larder.New()
	set := b.Rack().With(b.Rack().With(nil, "mix.grams.0", 0), "mix.grams.1", 0)
	if got := b.Rack().At(b.Settled(set, "mix.grams.1"), "mix.grams.0"); got != 1 {
		t.Errorf("the first part weighs %d g", got)
	}
}

func TestEntries(t *testing.T) {
	t.Parallel()
	b := larder.New()
	var under []string
	for _, s := range []leaves.Subject{larder.Sweets, larder.Workshop, larder.History} {
		for _, e := range b.Entries(s) {
			under = append(under, e.Name+": "+e.Under)
		}
	}
	for _, want := range []string{"Toffee: hard and brown", "Fudge: soft", "Fudge in cups: recipe, today", "An old way: recipe, 1891", "Moment 1: 1500", "A Late Cook: who wrote it down"} {
		if !slices.Contains(under, want) {
			t.Errorf("%q is not in %q", want, under)
		}
	}
}

// The signs of the tiles stay within their room; a line of time has the moments of its years alone.
func TestTheSignsOfTheTiles(t *testing.T) {
	t.Parallel()
	const wide, high, first, last = 400, 200, 1500, 1800
	r := leaves.Room{W: wide, H: high}
	for name, of := range map[string]leaves.Drawing{"flask": compendium.Flask, "stack": compendium.Stack(compendium.Share{Of: 60}, compendium.Share{Of: 40})} {
		for _, m := range of(r) {
			for _, p := range m.(leaves.Poly).At {
				if p[0] < 0 || p[0] > wide || p[1] < 0 || p[1] > high {
					t.Errorf("the %s goes to %v", name, p)
				}
			}
		}
	}
	held, red := 0, 0
	for _, m := range larder.Held().Moments {
		if m.Year >= first && m.Year <= last {
			held++
		}
	}
	for _, m := range larder.New().History.Ticks(first, last)(r) {
		if p, is := m.(leaves.Poly); is && p.Ink == leaves.Red {
			red++
		}
	}
	if red != held || held == len(larder.Held().Moments) {
		t.Errorf("%d moments are drawn, not %d", red, held)
	}
}

// Ways of one name say what they lead to; two of one sort are told apart by what stands under their names.
func TestWaysOfOneNameAreToldApart(t *testing.T) {
	t.Parallel()
	b := larder.New()
	const name = "Toffee"
	for _, c := range []struct {
		at   told.Ref
		to   []told.Ref
		want []string
	}{
		{"sweet/toffee", []told.Ref{"moment/m1", "recipe/cups", "page/line"}, []string{"Toffee, the moment", "Toffee, the recipe", "Toffee, the page"}},
		{"recipe/old", []told.Ref{"recipe/cups", "person/late"}, []string{"Toffee, A cook book", "Toffee, the person"}},
		{"page/line", []told.Ref{"patent/US 1", "patent/US 2"}, []string{"Toffee, Somebody", "Toffee, Somebody else"}},
		{"moment/m2", []told.Ref{"moment/m1", "sweet/plain", "sweet/toffee"}, []string{"Toffee, " + b.Pages.Of.Moments.One("m1").Date, name, "Toffee, hard and brown"}},
	} {
		at, _ := b.Pages.Link(c.at)
		var ways []leaves.Button
		for _, r := range c.to {
			room, _ := b.Pages.Link(r)
			ways = append(ways, leaves.Button{Label: name, Act: leaves.To(room.Link)})
		}
		see := []leaves.Block{leaves.See{Ways: append(ways, leaves.Button{Label: "Another"})}}
		of := b.Pages.Apart(at.Link, leaves.Leaf{Called: name, Wide: []leaves.Column{{Blocks: see}}, Tall: see})
		for _, blocks := range [][]leaves.Block{of.Wide[0].Blocks, of.Tall} {
			var got []string
			for _, w := range blocks[0].(leaves.See).Ways {
				got = append(got, w.Label)
			}
			if want := append(slices.Clone(c.want), "Another"); !slices.Equal(got, want) {
				t.Errorf("from %s: %q, not %q", c.at, got, want)
			}
		}
		if see[0].(leaves.See).Ways[0].Label != name {
			t.Error("the page it was made from has changed")
		}
	}
}
