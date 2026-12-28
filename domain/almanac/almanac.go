// Package almanac is what an app tells of a subject in the words of its sources: things, the moments of
// its history, people, recipes, patents, foods and warnings. Each of them is found by a Ref of its sort
// and its ID.
package almanac

import (
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/gallery"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/told"
)

// The sorts of what is not a Thing of a sort of the app's own.
const (
	MomentSort = "moment"
	PersonSort = "person"
	RecipeSort = "recipe"
	PatentSort = "patent"
	// PageSort is that of a page of the app that is not of one thing.
	PageSort = "page"
)

// Thing is anything with a page of its own. Sort says which of the app's lists it is in, Group which
// part of that list; Under is a line under its name and Also are other names that find it.
type Thing struct {
	ID, Name    string
	Under       string        `json:",omitempty"`
	Sort, Group string        `json:",omitempty"`
	Also        []string      `json:",omitempty"`
	Words       []cited.Words `json:",omitempty"`
	Asides      []told.Aside  `json:",omitempty"`
	Facts       []told.Fact   `json:",omitempty"`
	Photographs []string      `json:",omitempty"`
	See         []told.Ref    `json:",omitempty"`
}

// Article is the title of the first Wikipedia article its words are from; empty for none.
func (t Thing) Article() string {
	for _, w := range t.Words {
		if title, of := strings.CutPrefix(w.From.Name, cited.FromWiki); of {
			return title
		}
	}
	return ""
}

// Says are its sentences.
func (t Thing) Says() (out []string) {
	for _, w := range t.Words {
		out = append(out, w.Sentences...)
	}
	return out
}

// Moment is one of the history. Date is as its source writes it, Year where it stands on the line of
// time, Kind what sort of moment it is. Contested says what speaks against it; empty where nothing does.
type Moment struct {
	Thing
	Date      string
	Year      int
	Place     string
	Region    string
	Kind      string
	People    []string `json:",omitempty"`
	Contested string   `json:",omitempty"`
}

// Person is someone of the history. Life is as its source writes it, Year when they were born, as near as
// is known; 0 for not known, which stands last.
type Person struct {
	Thing
	Life    string
	Year    int      `json:",omitempty"`
	Moments []string `json:",omitempty"`
}

// Recipe is one as its source prints it. Of is the thing it makes and Group the list it stands in. Old
// says that it is shown as history. Amounts and Steps are its parts where its source has them apart;
// Printed is its running text. Warns are the IDs of the warnings that its page shows.
type Recipe struct {
	ID, Name    string
	Of          told.Ref `json:",omitempty"`
	Group       string
	Book        string
	Page        string   `json:",omitempty"`
	Year        int      `json:",omitempty"`
	Old         bool     `json:",omitempty"`
	Heat        []string `json:",omitempty"`
	Amounts     []string `json:",omitempty"`
	Steps       []string `json:",omitempty"`
	Printed     []string `json:",omitempty"`
	Warns       []string `json:",omitempty"`
	Photographs []string `json:",omitempty"`
	From        cited.Source
}

// Patent is one, by its number. Drawing is its drawing's photograph; empty where none may be shown.
type Patent struct {
	ID, Title, Inventor, Filed, Granted, Address string
	Year                                         int
	Drawing                                      string `json:",omitempty"`
}

// Warning is what an authority says of a danger. Must is what its licence asks to be said with it, Seen
// the day its page was last looked over.
type Warning struct {
	ID, Title string
	Words     []string
	Must      string `json:",omitempty"`
	Seen      string `json:",omitempty"`
	From      cited.Source
}

// Food is what 100 g of one holds, in grams, as the table it is from gives it. A part that is not in Holds
// is not known.
type Food struct {
	ID, Name, Table string
	Holds           map[string]float64
}

// Held is everything an app tells of.
type Held struct {
	Things      []Thing
	Moments     []Moment
	People      []Person
	Recipes     []Recipe
	Patents     []Patent
	Warnings    []Warning
	Foods       []Food
	Photographs []gallery.Photograph
}

// Almanac finds what is held.
type Almanac struct {
	Things   []Thing
	Moments  *keyed.List[Moment]
	People   *keyed.List[Person]
	Recipes  *keyed.List[Recipe]
	Patents  *keyed.List[Patent]
	Warnings *keyed.List[Warning]
	Foods    *keyed.List[Food]
	Gallery  *gallery.List

	sorts map[string]*keyed.List[Thing]
}

// New is an almanac of what is held.
func New(h Held) *Almanac {
	a := &Almanac{
		Things: h.Things, Moments: keyed.New(h.Moments, func(v *Moment) string { return v.ID }), People: keyed.New(h.People, func(v *Person) string { return v.ID }),
		Recipes: keyed.New(h.Recipes, func(v *Recipe) string { return v.ID }), Patents: keyed.New(h.Patents, func(v *Patent) string { return v.ID }),
		Warnings: keyed.New(h.Warnings, func(v *Warning) string { return v.ID }), Foods: keyed.New(h.Foods, func(v *Food) string { return v.ID }),
		Gallery: gallery.New(h.Photographs), sorts: map[string]*keyed.List[Thing]{},
	}
	of := map[string][]Thing{}
	for _, t := range h.Things {
		of[t.Sort] = append(of[t.Sort], t)
	}
	for sort, all := range of {
		a.sorts[sort] = keyed.New(all, thingID)
	}
	return a
}

func thingID(t *Thing) string { return t.ID }

// Of are the things of a sort, in their order; none for a sort there is not.
func (a *Almanac) Of(sort string) *keyed.List[Thing] {
	if l := a.sorts[sort]; l != nil {
		return l
	}
	return keyed.New(nil, thingID)
}

// Group are the things of a part of a sort, in their order.
func (a *Almanac) Group(sort, group string) []*Thing {
	return a.Of(sort).Where(func(t *Thing) bool { return t.Group == group })
}

// One is the thing a Ref names, be it a moment or a person; nil for none.
func (a *Almanac) One(r told.Ref) *Thing {
	sort, id := r.Of()
	switch sort {
	case MomentSort:
		if m := a.Moments.One(id); m != nil {
			return &m.Thing
		}
		return nil
	case PersonSort:
		if p := a.People.One(id); p != nil {
			return &p.Thing
		}
		return nil
	}
	return a.Of(sort).One(id)
}

// Making are the recipes of what a thing is.
func (a *Almanac) Making(of told.Ref) []*Recipe {
	return a.Recipes.Where(func(r *Recipe) bool { return r.Of == of })
}

// Has says that there is what a Ref names, a page of the app aside.
func (a *Almanac) Has(r told.Ref) bool {
	sort, id := r.Of()
	switch sort {
	case RecipeSort:
		return a.Recipes.One(id) != nil
	case PatentSort:
		return a.Patents.One(id) != nil
	}
	return a.One(r) != nil
}
