package atlas

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/keyed"
)

// piece is a thing that is chosen by its sort and by who holds it.
type piece struct{ sort, holder string }

var (
	pieces = []piece{{"pen", "Hall"}, {"ink", "Barn"}, {"pen", "Barn"}, {"pen", ""}, {"cup", "Attic"}}
	by     = Headings[piece]{
		{Value: func(p *piece) string { return p.sort }, Called: strings.ToUpper, Many: "sorts"},
		{Value: func(p *piece) string { return p.holder }, Within: func(v string) string { return "the " + v }, Order: MostFirst, Many: "holders"},
	}
)

// chosen are the values of each heading, those of one parted by a blank.
func chosen(under ...string) []keyed.Names {
	out := make([]keyed.Names, len(under))
	for i, values := range under {
		for _, v := range strings.Fields(values) {
			out[i] = out[i].Turned(v)
		}
	}
	return out
}

// Any of the values under one heading will do; each heading with one has to fit.
func TestWhatFits(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of   []keyed.Names
		want []int
	}{
		{chosen("", ""), []int{0, 1, 2, 3, 4}}, {chosen("pen", ""), []int{0, 2, 3}}, {chosen("pen", "Barn"), []int{2}},
		{chosen("pen cup", "Barn Attic"), []int{2, 4}}, {chosen("ink", "Hall"), nil},
	} {
		var got []int
		for i := range pieces {
			if by.Fits(&pieces[i], c.of) {
				got = append(got, i)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q fits %v, not %v", c.of, got, c.want)
		}
	}
}

// The choices are those that something has, in the order of the things or by how many have them,
// each with its name, its number and its place.
func TestTheOptionsUnderHeadings(t *testing.T) {
	t.Parallel()
	const want = "[[{PEN 3 true 0} {INK 1 false 1} {CUP 1 false 2}] [{Barn 2 false 0} {Attic 1 false 1} {Hall 1 true 2}]]"
	if got := fmt.Sprint(by.Options(pieces, chosen("pen", "Hall"))); got != want {
		t.Errorf("they are %s", got)
	}
}

// What nothing has is no longer chosen.
func TestWhatIsChosenIsMended(t *testing.T) {
	t.Parallel()
	if got := by.Mended(pieces, chosen("pen spoon", "Cellar")); !slices.Equal(got, chosen("pen", "")) {
		t.Errorf("it is %q", got)
	}
}

// What is chosen is said in words, a long list by its number.
func TestWhatIsChosenInWords(t *testing.T) {
	t.Parallel()
	for want, of := range map[string][]keyed.Names{
		"": chosen("", ""), "PEN": chosen("pen", ""), "the Barn or the Hall": chosen("", "Hall Barn"),
		"any of 3 sorts; the Attic": chosen("pen ink cup", "Attic"),
	} {
		if got := by.InWords(pieces, of); got != want {
			t.Errorf("%q is said as %q, not %q", of, got, want)
		}
	}
}

func TestExhibitsInWords(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"Tablet: an account of barley": "Tablet", "Quill": "Quill"} {
		if got := InShort(name); got != want {
			t.Errorf("%q is %q in short", name, got)
		}
	}
	for n, want := range map[int]string{0: "0 pens", 1: "1 pen", 1200: "1,200 pens"} {
		if got := HowMany(n, "pen"); got != want {
			t.Errorf("%d of them are %q", n, got)
		}
	}
}

// Some of many reach from the first to the last, none twice; few are all of them.
func TestSpread(t *testing.T) {
	t.Parallel()
	of := []int{0, 1, 2, 3, 4, 5, 6}
	for n, want := range map[int][]int{0: {}, 1: {0}, 2: {0, 6}, 3: {0, 3, 6}, 7: of, 9: of} {
		if got := Spread(of, n); !slices.Equal(got, want) {
			t.Errorf("%d of them are %v, not %v", n, got, want)
		}
	}
}
