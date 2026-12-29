package compendium_test

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/testkit/leafkit/larder"
)

// parted is a recipe of so many amounts and steps, both under headings.
func parted(amounts, steps int) compendium.Pages {
	p := larder.New().Pages
	r := almanac.Recipe{ID: "parted", Name: "Parted", Group: "Sweets", Book: "A book", Amounts: []string{"[The dough]"}, From: cited.Source{Name: "A book", Address: "https://example.com/", Licence: "public domain"}}
	for i := range amounts {
		r.Amounts = append(r.Amounts, fmt.Sprintf("%d g of part %d", i+1, i+1))
	}
	for i := range steps {
		if i%3 == 0 {
			r.Steps = append(r.Steps, fmt.Sprintf("[Part %d]", i/3+1))
		}
		r.Steps = append(r.Steps, "Step. "+strings.Repeat("Stir it well. ", 12))
	}
	p.Of = almanac.New(almanac.Held{Recipes: []almanac.Recipe{r}})
	return p
}

// The parts of a recipe stand under their headings: no page ends with one and the numbers go on over all of them. Many
// amounts stand in two columns.
func TestARecipeInParts(t *testing.T) {
	t.Parallel()
	const steps = 14
	p := parted(20, steps)
	next, two := 1, false
	first, _ := p.Recipe("parted", 0)
	if first.Listing.Rows < 2 {
		t.Fatalf("%d pages", first.Listing.Rows)
	}
	for from := range first.Listing.Rows {
		of, _ := p.Recipe("parted", from)
		for _, b := range of.Tall {
			switch b := b.(type) {
			case leaves.Items:
				two = two || b.Across == 2 && b.Rows[0].Name == "The dough:"
			case leaves.Steps:
				if b.First != next {
					t.Errorf("page %d begins with step %d, not %d", from, b.First, next)
				}
				next += almanac.Numbered(b.Steps)
				if last, is := almanac.Heading(b.Steps[len(b.Steps)-1]); is && len(b.Steps) > 1 {
					t.Errorf("page %d ends with the heading %s", from, last)
				}
			}
		}
	}
	if next != steps+1 || !two {
		t.Errorf("%d steps are told; two columns: %v", next-1, two)
	}
}
