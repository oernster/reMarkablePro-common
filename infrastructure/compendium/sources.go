package compendium

import (
	"context"
	"image"

	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"
)

// Quoted is what an app has built in that is in the words of others or is a figure of theirs.
type Quoted struct {
	Of *almanac.Almanac
	// Words are those that stand outside the almanac, Also the sources of figures there.
	Words []sources.Told
	Also  []cited.Source
	Heads sources.Heads
	// Within is the folder, inside that of the data, that holds the photographs.
	Within string
}

// Told are all the sentences of others, wherever they stand.
func (q Quoted) Told() []sources.Told {
	out := append([]sources.Told{}, q.Words...)
	add := func(of string, some ...cited.Words) {
		for _, w := range some {
			if len(w.Sentences) > 0 {
				out = append(out, sources.Told{Of: of, Words: w})
			}
		}
	}
	thing := func(t almanac.Thing) {
		add(t.ID, t.Words...)
		for _, a := range t.Asides {
			add(t.ID, a.Words)
		}
	}
	for _, t := range q.Of.Things {
		thing(t)
	}
	for _, m := range q.Of.Moments.All() {
		thing(m.Thing)
	}
	for _, p := range q.Of.People.All() {
		thing(p.Thing)
	}
	for _, w := range q.Of.Warnings.All() {
		add(w.ID, cited.Words{Sentences: w.Words, From: w.From})
	}
	for _, r := range q.Of.Recipes.All() {
		for _, some := range [][]string{r.Printed, r.Amounts, r.Steps} {
			add(r.ID, cited.Words{Sentences: unheaded(some), From: r.From})
		}
	}
	return out
}

// unheaded are the lines of a recipe as its source has them: a heading without the brackets that mark it here.
func unheaded(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i], _ = almanac.Heading(l)
	}
	return out
}

// Shots are the photographs.
func (q Quoted) Shots() (out []sources.Named) {
	for _, p := range q.Of.Gallery.All() {
		s := sources.Shot{Key: p.ID, Picture: p.Picture}
		if len(p.Part) > 0 {
			s.Part = image.Rect(p.Part[0], p.Part[1], p.Part[2], p.Part[3])
		}
		out = append(out, sources.Named{Shot: s, Name: p.Shows})
	}
	return out
}

// patentTerms are what is taken of a patent.
const patentTerms = "a date, a title and names only"

// Credits are the sources of everything built in, as SOURCES.md says it.
func (q Quoted) Credits() string {
	var from []cited.Source
	for _, w := range q.Told() {
		from = append(from, w.From)
	}
	fact := func(t almanac.Thing) {
		for _, f := range t.Facts {
			from = append(from, f.From)
		}
	}
	for _, t := range q.Of.Things {
		fact(t)
	}
	for _, m := range q.Of.Moments.All() {
		fact(m.Thing)
	}
	for _, r := range q.Of.Recipes.All() {
		from = append(from, r.From)
	}
	for _, p := range q.Of.Patents.All() {
		from = append(from, cited.Source{Name: "Patent " + p.ID, Address: p.Address, Licence: patentTerms})
	}
	var named []cited.Source
	for _, s := range append(from, q.Also...) {
		if s.Name != "" {
			named = append(named, s)
		}
	}
	return sources.Credited(q.Heads, q.Shots(), named)
}

// Parts are what a command that packs an app does: it holds the sentences to their sources, makes the
// photographs and writes the credits. pages is how the other pages are read, fit how a picture is made to fit
// a box.
func (q Quoted) Parts(by sources.Holding, pages sources.Reading, fit func(image.Image, image.Point) image.Image) []sources.Part {
	return []sources.Part{
		{Name: "articles", Do: func(ctx context.Context) (string, error) {
			of, _ := sources.Passages(q.Told())
			return by.Articles(ctx, of)
		}},
		{Name: "pages", Do: func(ctx context.Context) (string, error) {
			_, of := sources.Passages(q.Told())
			return by.Pages(ctx, of, pages)
		}},
		{Name: "photographs", Do: func(ctx context.Context) (string, error) {
			return by.Photographs(ctx, fit, q.Within, sources.Shots(q.Shots()))
		}},
		{Name: "credits", Do: func(context.Context) (string, error) { return by.WriteCredits(q.Credits()) }},
	}
}
