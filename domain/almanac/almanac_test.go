package almanac_test

import (
	"slices"
	"strings"
	"testing"

	. "remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit/larder"
)

// Everything is found by its Ref; what is not there is nothing.
func TestFinding(t *testing.T) {
	t.Parallel()
	a := New(larder.Held())
	for ref, want := range map[told.Ref]string{"sweet/fudge": "Fudge", "moment/m1": "Moment 1", "person/early": "An Early Cook"} {
		if one := a.One(ref); one == nil || one.Name != want {
			t.Errorf("%s is %+v", ref, one)
		}
	}
	for _, ref := range []told.Ref{"sweet/none", "moment/none", "person/none", "recipe/none", "patent/none", "nothing/at-all"} {
		if a.One(ref) != nil || a.Has(ref) {
			t.Errorf("there is a %s", ref)
		}
	}
	if !a.Has("recipe/cups") || !a.Has("patent/US 1") || !a.Has("sweet/fudge") {
		t.Error("what is held is not there")
	}
	if of := a.Making("sweet/fudge"); len(of) != 1 || of[0].ID != "cups" {
		t.Errorf("the recipes of fudge are %+v", of)
	}
	if of := a.Group(larder.Sweet, "soft"); len(of) != 2 {
		t.Errorf("%d are soft", len(of))
	}
	toffee := a.One("sweet/toffee")
	if toffee.Article() != "Toffee" || len(toffee.Says()) != 2 {
		t.Errorf("toffee is told of as %+v", toffee)
	}
	if (Thing{}).Article() != "" {
		t.Error("nothing has an article")
	}
}

// What is wrong is told by name; what is right is not.
func TestFaults(t *testing.T) {
	t.Parallel()
	good := larder.Held()
	good.Things[0].See = []told.Ref{"page/line", "sweet/fudge"}
	good.Recipes[2].Of = ""
	if f := New(good).Faults("line"); len(f) > 0 {
		t.Fatalf("what is right has faults: %q", f)
	}
	h := good
	h.Things = append(slices.Clone(h.Things), Thing{ID: "fudge", Sort: larder.Sweet, Words: []cited.Words{{}}, Photographs: []string{"none"}, See: []told.Ref{"page/other"}}, Thing{})
	h.Moments = append(slices.Clone(h.Moments), Moment{Thing: Thing{ID: "bare", Name: "Bare"}, People: []string{"nobody"}})
	h.People = append(slices.Clone(h.People), Person{Thing: Thing{ID: "p", Name: "P"}, Moments: []string{"never"}})
	h.Recipes = append(slices.Clone(h.Recipes), Recipe{ID: "r", Of: "sweet/none", Warns: []string{"no such"}})
	h.Patents = append(slices.Clone(h.Patents), Patent{ID: "x", Drawing: "not drawn"})
	all := strings.Join(New(h).Faults("line"), "; ")
	for _, want := range []string{
		`"fudge" is there twice`, "has no name", "words with no source", `no photograph "none"`, `"page/other", which is not there`, "has no sort",
		"bare: has no date", `no person "nobody"`, `no moment "never"`, "r: has no name, no book", "r: says nothing", `"sweet/none", which is not there`, `no warning "no such"`, `no photograph "not drawn"`,
	} {
		if !strings.Contains(all, want) {
			t.Errorf("%q does not say %q", all, want)
		}
	}
}
