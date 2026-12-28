// Package larder is a small made-up almanac of a kitchen, for the tests of the pages that every such app
// has. Only test files may import it.
package larder

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/told"
)

// The subjects.
const (
	Sweets leaves.Subject = iota + 1
	Workshop
	History
	Laboratory
)

// The sort of the things and the views of their pages.
const (
	Sweet      = "sweet"
	SweetView  = "sweet"
	RecipeView = "recipe"
	kind       = "Sources"
)

func words(from string, of ...string) []cited.Words {
	return []cited.Words{{Sentences: of, From: cited.Source{Name: from, Licence: "CC BY-SA 4.0"}}}
}

// Held is what the almanac holds: enough of everything for a list to take more than a page.
func Held() almanac.Held {
	h := almanac.Held{
		Things: []almanac.Thing{
			{ID: "toffee", Name: "Toffee", Under: "hard and brown", Sort: Sweet, Group: "hard", Also: []string{"tuffy"}, Words: words(cited.FromWiki+"Toffee", "It is boiled.", "It sets hard."),
				Asides: []told.Aside{{Label: "Its name", Words: words("A dictionary", "Nobody knows.")[0]}}, Facts: []told.Fact{{Name: "Class", Value: "boiled"}},
				Photographs: []string{"tray"}, See: []told.Ref{"sweet/fudge", "page/toffee", "page/line", "moment/m1", "page/none", "nothing/at-all", "patent/US 1", "recipe/cups"}},
			{ID: "fudge", Name: "Fudge", Sort: Sweet, Group: "soft", Words: words(cited.FromWiki+"Fudge", "It is grained."), Photographs: []string{"tray", "bowl"}},
			{ID: "plain", Name: "Plain sweet", Sort: Sweet, Group: "soft", Facts: []told.Fact{{Name: "Sugars", Value: "80 g", From: cited.Source{Name: "A table"}}}},
		},
		People: []almanac.Person{
			{Thing: almanac.Thing{ID: "late", Name: "A Late Cook", Under: "who wrote it down", Words: words("A book", "They cooked.")}, Life: "1850 to 1900", Year: 1850, Moments: []string{"m1", "m2"}},
			{Thing: almanac.Thing{ID: "early", Name: "An Early Cook", Under: "who began", Photographs: []string{"bowl"}, Words: words("A book", "They began.")}, Life: "1700 to 1760", Year: 1700, Moments: []string{"m3"}},
			{Thing: almanac.Thing{ID: "unknown", Name: "A Cook of whom little is known", Under: "who may have been", Words: words("A book", "They were there.")}, Life: "not known"},
		},
		Recipes: []almanac.Recipe{
			{ID: "cups", Name: "Fudge in cups", Of: "sweet/fudge", Group: "Of today", Book: "A cook book", Heat: []string{"Boil to 238 °F."}, Amounts: []string{"2 cups of sugar", "1 cup of milk", "butter the size of a walnut", "½ teaspoon salt", "3 eggs", "1/4 cup (60 ml) cream", "one pound of sugar", "4 or 5 drops of oil", "2 to 3 apples", "10 g of salt"},
				Steps: []string{"Boil it to 238 °F.", "Beat it."}, Warns: []string{"burns"}, Photographs: []string{"tray"}, From: cited.Source{Name: "A cook book", Licence: "CC BY-SA 4.0"}},
			{ID: "old", Name: "An old way", Group: "Old", Book: "An old book", Page: "12", Year: 1891, Old: true, Printed: longWords(), From: cited.Source{Name: "An old book", Licence: "public domain"}},
			{ID: "undated", Name: "Of no known year", Of: "sweet/none", Group: "Old", Book: "Another", Old: true, Amounts: []string{"salt"}, Printed: []string{"Boil."}, Photographs: []string{"tray"}, From: cited.Source{Name: "Another", Licence: "public domain"}},
			{ID: "halves", Name: "By halves", Group: "Of today", Book: "A cook book", Heat: []string{"115 °F", "240 °F", "250 °F", "300 °F"}, Amounts: append(strings.Split(strings.Repeat("3 cups of sugar;1 teaspoon of vanilla extract that somebody made by hand;", 5), ";")[:9], "1 lb of sugar"), Steps: []string{"Boil it."}, Warns: []string{"long", "eggs"}, From: cited.Source{Name: "A cook book", Licence: "CC BY-SA 4.0"}},
			{ID: "hot", Name: "Twice warned", Group: "Of today", Book: "A cook book", Amounts: strings.Split(strings.Repeat("3 cups of sugar;1 teaspoon of vanilla extract that somebody made by hand;", 5), ";")[:9], Steps: longWords(), Warns: []string{"long", "eggs"}, Photographs: []string{"tray"}, From: cited.Source{Name: "A cook book", Licence: "CC BY-SA 4.0"}},
			{ID: "told", Name: "Told in one breath", Group: "Of today", Book: "A cook book", Printed: []string{strings.Join(longWords()[:9], " "), "Eat it."}, Warns: []string{"long"}, Photographs: []string{"bowl"}, From: cited.Source{Name: "A cook book", Licence: "CC BY-SA 4.0"}},
			{ID: "shown", Name: "Shown and told", Group: "Of today", Book: "A cook book", Printed: []string{"Boil it."}, Photographs: []string{"bowl"}, From: cited.Source{Name: "A cook book", Licence: "CC BY-SA 4.0"}},
			{ID: "many", Name: "Of many parts", Group: "Of today", Book: "A cook book", Amounts: strings.Split(strings.Repeat("1 cup of sugar;", 15)+"salt", ";"), Steps: []string{"Boil it."}, From: cited.Source{Name: "A cook book", Licence: "CC BY-SA 4.0"}},
		},
		Patents: []almanac.Patent{
			{ID: "US 1", Title: "A pan", Inventor: "Somebody", Filed: "1 May 1890", Granted: "2 June 1891", Year: 1891, Drawing: "bowl"},
			{ID: "US 2", Title: "A spoon", Inventor: "Somebody else", Filed: "not given", Granted: "3 July 1900", Year: 1900},
		},
		Warnings: []almanac.Warning{{ID: "long", Title: "Hot sugar: mind your hands", Words: longWords()[:3], Must: "Information that must be said to come from where it does, under a licence of its own", Seen: "looked over in 2026", From: cited.Source{Name: "A health authority", Licence: "OGL v3.0"}}, {ID: "burns", Title: "Hot sugar", Words: []string{"Cool the burn."}, Must: "As it must be said", Seen: "looked over in 2026", From: cited.Source{Name: "A health authority", Licence: "OGL v3.0"}}, {ID: "eggs", Title: "Raw or lightly cooked egg", Words: longWords()[:3], From: cited.Source{Name: "A food authority", Licence: "OGL v3.0"}}},
		Foods: []almanac.Food{
			{ID: "sugar", Name: "Sugar", Table: "A table", Holds: map[string]float64{"sugars": 100, "fat": 0}}, {ID: "butter", Name: "Butter", Table: "A table", Holds: map[string]float64{"sugars": 0, "fat": 80}},
			{ID: "water", Name: "Water", Table: "A table", Holds: map[string]float64{"sugars": 0, "fat": 0}}, {ID: "unknown", Name: "Unmeasured", Table: "A table"},
			{ID: "cream", Name: "Cream", Table: "A table", Holds: map[string]float64{"fat": 40}},
		},
		Photographs: []gallery.Photograph{
			{ID: "tray", Shows: "A tray of it", Wide: 400, High: 300, Picture: cited.Picture{Maker: "Somebody", Licence: "CC0 1.0"}},
			{ID: "bowl", Shows: "In a bowl", Wide: 300, High: 400, Picture: cited.Picture{Maker: "Somebody else", Licence: "CC BY 4.0"}},
		},
	}
	kinds, regions := []string{"making", "trade", "", "making"}, []string{"Europe", "Asia"}
	for i := range 20 {
		m := almanac.Moment{Thing: almanac.Thing{ID: "m" + strconv.Itoa(i+1), Name: "Moment " + strconv.Itoa(i+1), Words: words(cited.FromWiki+"Sweets", "It happened.")}, Date: strconv.Itoa(1500 + 20*i), Year: 1500 + 20*i, Place: "Somewhere", Region: regions[i%2], Kind: kinds[i%4]}
		h.Moments = append(h.Moments, m)
	}
	h.Moments[0].People, h.Moments[0].Contested, h.Moments[0].Photographs = []string{"late"}, "by another book", []string{"bowl"}
	h.Moments[2].Kind = "alone"
	h.Moments[2].Place = ""
	for i := range h.Moments {
		if h.Moments[i].Kind == "" {
			h.Moments[i].Kind = "trade"
		}
	}
	return h
}

func longWords() (out []string) {
	for range 40 {
		out = append(out, "Take what there is of it and stir it well until it is as thick as it was in the old days.")
	}
	return out
}

// Book is the app.
type Book struct {
	Pages   compendium.Pages
	History *compendium.History
	Lab     *compendium.Laboratory
}

// Whose is whose the figures of the foods are.
const Whose = "A table, public domain."

// New is the app of an almanac.
func New() *Book {
	of := almanac.New(Held())
	h := &compendium.History{
		Subject: History, Pace: dates.Pace{{From: 1500, To: 1700, Step: 100, Share: 40}, {From: 1700, To: 1900, Step: 50, Share: 60}},
		Regions: []compendium.Region{{Name: "Europe", Of: "Europe"}, {Name: "Asia", Of: "Asia"}, {Name: "Nowhere", Of: "Nowhere"}}, Ways: []told.Ref{"moment/m3", "page/alone"}, Credit: "Made up for the tests.",
	}
	p := compendium.Pages{Of: of, Rooms: map[string]compendium.Room{"toffee": {Name: "Toffee", Link: leaves.At(Sweets, "", "")}, "line": {Name: "Through time", Link: leaves.At(History, "", "")}, "alone": {Name: "What stands alone", Link: h.OfKind("alone")}}}
	p.Homes = h.Stands()
	p.Homes[Sweet] = compendium.Home{One: "the sweet", Subject: Sweets, View: SweetView, Back: leaves.Button{Label: "Sweets", Act: leaves.To(leaves.At(Sweets, "", ""))}}
	p.Homes[almanac.RecipeSort] = compendium.Home{One: "the recipe", Subject: Workshop, View: RecipeView, Back: leaves.Button{Label: "Recipes", Act: leaves.To(leaves.At(Workshop, "", ""))}}
	h.Pages = p
	return &Book{Pages: p, History: h.Opened(), Lab: &compendium.Laboratory{
		Pages: p, Subject: Laboratory, Offered: p.Foods("sugar", "butter", "none", "cream", "water", "unknown"), Foods: Whose, Want: 1500,
		Scale: []compendium.Start{{Food: "sugar", Grams: 450}, {Food: "butter", Grams: 150}}, Mixed: []compendium.Start{{Food: "sugar", Grams: 300}, {Food: "cream", Grams: 100}},
		Parts: []compendium.Shown{{Holds: "sugars", Name: "sugars", Fill: leaves.Fill{Hue: leaves.Orange}}, {Holds: "fat", Name: "fat", Fill: leaves.Fill{Hue: leaves.Yellow}}},
		Marks: []compendium.Mark{{From: 0, To: 5, Words: "a fridge", Fill: leaves.Fill{Hue: leaves.Cyan}}}, Cold: 0, Hot: 200, Each: 20, Warm: 114,
		Under: map[string]compendium.Around{compendium.ScalerView: {Says: []string{"Times do not grow with it."}, See: []told.Ref{"sweet/fudge"}}},
	}}
}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return []string{"Sweets", "Workshop", "History", "Laboratory"} }

// Rack is the dials.
func (b *Book) Rack() dials.Rack {
	r := dials.Rack{}
	b.Lab.Rack(r)
	return r
}

// Settled puts right what the dial turned has upset.
func (b *Book) Settled(set dials.Set, turned string) dials.Set {
	return b.Lab.Settled(b.Rack(), set, turned)
}

// NotFor is why there is nothing to write on a page.
func (*Book) NotFor() string { return "Notes are for a page about one thing." }

// Behind is whose the figures of a subject are.
func (*Book) Behind(leaves.Subject) []string { return []string{"Made up for the tests."} }

// Entries are what Find finds.
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	switch of {
	case Sweets:
		return b.Pages.Entries(Sweet)
	case Workshop:
		return b.Pages.Entries(almanac.RecipeSort)
	case History:
		return b.Pages.Entries(almanac.MomentSort, almanac.PersonSort)
	}
	return leaves.PagesOf(b, of, "", compendium.ScalerView, compendium.MixView)
}

// Front is the front page.
func (b *Book) Front() leaves.Front { return b.front(newYear) }

// Fronts are those of some days on end; one has more words than any page has room for.
func (b *Book) Fronts() (out []leaves.Front) {
	const days = 5
	for i := range days {
		out = append(out, b.front(newYear.AddDays(i)))
	}
	out[0].Words = []string{strings.Repeat("far too long ", 200)}
	return out
}

var newYear = dates.Date{Year: 2026, Month: 1, Day: 1}

func (b *Book) front(day dates.Date) leaves.Front {
	ref, of := b.Pages.Daily(day, Sweet)
	return leaves.Front{
		Heading: "Sweet of the day", Name: of.Name, Words: of.Says(), Picture: b.Pages.Face(of), Link: b.Pages.Act(ref).Link, Note: "Made up for the tests.",
		Tiles: []leaves.Tile{
			{Name: "Sweets", Count: "three", Draw: b.Pages.Beside("tray", "bowl", "none")}, {Name: "Workshop", Count: "four recipes", Draw: compendium.Scales},
			{Name: "History", Count: "20 moments", Draw: b.History.Ticks(1500, 1800)}, {Name: "Laboratory", Count: "four experiments", Draw: compendium.Thermometer},
		},
	}
}

// Leaf is a page.
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	of, has := b.leaf(at, set)
	return b.Pages.Apart(at, of), has
}

func (b *Book) leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	d := leaves.Reckoner{Rack: b.Rack(), Set: set}
	switch at.Subject {
	case Sweets:
		return b.sweets(at)
	case Workshop:
		if at.View == RecipeView {
			var foot []leaves.Button
			if more, can := b.Lab.Times(at.ID); can {
				foot = append(foot, more)
			}
			return b.Pages.Recipe(at.ID, at.From, foot...)
		}
		all := b.Pages.Of.Recipes.Where(func(*almanac.Recipe) bool { return true })
		return compendium.List{Title: "Recipes", Rows: b.Pages.RecipeRows(all), Wide: 2, Tall: 2, Credit: "Made up."}.Leaf(at.From), at.View == ""
	case History:
		return b.History.Leaf(at)
	case Laboratory:
		if at.View == "" {
			return b.lab(), true
		}
		return b.Lab.Leaf(at, d)
	}
	return leaves.Leaf{}, false
}

func (b *Book) sweets(at leaves.Link) (leaves.Leaf, bool) {
	of := b.Pages.Of.Of(Sweet)
	all := append(b.Pages.Of.Group(Sweet, "hard"), b.Pages.Of.Group(Sweet, "soft")...)
	if at.View == "" {
		cards := leaves.Grid{Cards: b.Pages.Cards(Sweet, all, 0), Across: 2, Low: 300}
		return leaves.Leaf{Title: "Sweets", Kind: kind, Credit: "Made up.", Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Items{Rows: b.Pages.Rows(Sweet, all)}}}, {Share: 1, Blocks: []leaves.Block{cards}}}, Tall: []leaves.Block{cards, leaves.Items{Rows: b.Pages.Rows(Sweet, all)}}}, true
	}
	t := of.One(at.ID)
	if at.View != SweetView || t == nil {
		return leaves.Leaf{}, false
	}
	return b.Pages.Leaf(compendium.Page{Ref: told.Ref(Sweet + "/" + t.ID), Thing: t, Beside: compendium.Refs(Sweet, all), Credit: "Made up.", First: b.Pages.Warned("burns")}), true
}

func (b *Book) lab() leaves.Leaf {
	hundred := leaves.Draw{What: compendium.Hundred([]compendium.Share{{Of: 70, Fill: leaves.Fill{Hue: leaves.Orange}}, {Of: 30, Fill: leaves.Fill{Hue: leaves.White}}}), Low: 200}
	rows := leaves.Items{}
	for _, v := range [][2]string{{"Recipe scaler", compendium.ScalerView}, {"In cups", compendium.TimesView}, {"Make-up of a mix", compendium.MixView}, {"Temperature", compendium.WarmthView}} {
		rows.Rows = append(rows.Rows, leaves.Item{Name: v[0], Act: leaves.To(leaves.At(Laboratory, v[1], ""))})
	}
	return leaves.Leaf{Title: "Laboratory", Kind: compendium.Schematic, Credit: "Made up.", Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{rows}}, {Share: 1, Blocks: []leaves.Block{hundred}}}, Tall: []leaves.Block{hundred, rows}}
}
