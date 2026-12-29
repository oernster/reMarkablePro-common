package compendium

import (
	"math"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/told"
)

// AsHistory is said on the page of an old recipe.
const AsHistory = "Shown as history, not as guidance for today's kitchen."

const (
	recipeShot     = 300
	recipeLow      = 60
	recipeRows     = 5 // the lines a long amount may take
	recipesInTwo   = 9 // more amounts than this take two columns of the portrait page
	recipeHowShare = 1.15
)

// The room of a recipe's page and what its words take of it at their smallest, reckoned so that no page
// is given more than it holds. The painter measures; these only part the words into pages.
const (
	pageWide, columnWide = 1112.0, 1000.0 // the height of a landscape column; the width of its How
	pageTall, tallWide   = 1672.0, 1420.0
	leftWide, besideWide = 940.0, 720.0 // the first column; the amounts beside a photograph
	letter, lineDeep     = 20.0, 47.0
	boldLetter, boldDeep = 25.0, 42.0
	noteLetter, noteDeep = 18.0, 41.0
	apart, barDeep       = 22.0, 58.0
	warnFrame, warnSides = 110.0, 48.0
	stepApart, factApart = 14.0, 14.0
	factLetter           = 22.0 // of what stands beside the name of a fact
	factBeside           = 26.0
	factLeast            = .42 // the least share of the line that it has
	itemApart            = 18.0
	shotDeep             = recipeShot + 90.0 // with two lines of what it shows
)

// lines is how deep some words are in a place so wide.
func lines(s string, wide, letter, deep float64) float64 {
	return math.Ceil(float64(utf8.RuneCountInString(s))*letter/wide) * deep
}

// recipe is one as its page is put together.
type recipe struct {
	*almanac.Recipe
	warned []leaves.Warn
	facts  [][2]string
	shot   []leaves.Block
	says   []string
	asides []string
	// first is on its first page; over once what goes in has been told on a page of its own.
	first, over bool
	// also is that the app says more of it than its book.
	also bool
}

func (p Pages) recipe(r *almanac.Recipe) recipe {
	out := recipe{Recipe: r, warned: p.warnings(r.Warns...), says: r.Steps}
	if p.Also != nil {
		out.facts, out.also = p.Also(r), true
	}
	out.facts = append(out.facts, bookOf(r)...)
	if p.Asides != nil {
		out.asides = p.Asides(r)
	}
	if len(out.says) == 0 {
		out.says = r.Printed
	}
	if r.Page != "" {
		out.facts = append(out.facts, [2]string{"Page", r.Page})
	}
	for _, t := range append(r.Heat[:len(r.Heat):len(r.Heat)], strings.Join(r.Printed, " "), strings.Join(r.Steps, " ")) {
		for _, warm := range kitchen.Heat(t) {
			out.facts = once1(out.facts, [2]string{"Heat", warm})
		}
	}
	for _, s := range r.Photographs[:min(1, len(r.Photographs))] {
		out.shot = p.Shot(s, recipeShot, 0, 1)
	}
	return out
}

func warnDeep(w leaves.Warn, wide float64) float64 {
	wide -= warnSides
	return warnFrame + lines(w.Words, wide, letter, lineDeep) + lines(w.Whose, wide, noteLetter, noteDeep) + apart
}

func (r recipe) amountsDeep(wide float64) float64 {
	if len(r.Amounts) == 0 || r.over {
		return 0
	}
	sum := barDeep + apart + apart
	for _, a := range r.Amounts {
		sum += math.Max(recipeLow, lines(a, wide, boldLetter, boldDeep)+itemApart)
	}
	return sum
}

// amountsTwice is how deep they are in two columns.
func (r recipe) amountsTwice(wide float64) float64 {
	const between = 40
	half := (len(r.Amounts) + 1) / 2
	one, two := r, r
	thing := *r.Recipe
	thing.Amounts = r.Amounts[:half]
	one.Recipe = &thing
	other := *r.Recipe
	other.Amounts = r.Amounts[half:]
	two.Recipe = &other
	return math.Max(one.amountsDeep((wide-between)/2), two.amountsDeep((wide-between)/2))
}

func (r recipe) factsDeep(wide float64) float64 {
	sum := apart
	for _, f := range r.facts {
		if !r.also {
			sum += lines(f[0]+f[1], wide, letter, lineDeep) + factApart
			continue
		}
		value := math.Max(wide-letter*float64(utf8.RuneCountInString(f[0]))-factBeside, wide*factLeast)
		sum += lines(f[1], value, factLetter, lineDeep) + factApart
	}
	return sum
}

// put is where the parts of a page stand in landscape: what is beside the How, what is over it and what
// is under it. free is the room left for the words there.
type put struct {
	left, over, under []leaves.Block
	free              float64
}

// wide puts a page together. The amounts stand to the left; the warnings, the facts and the photograph
// join them while there is room.
func (r recipe) wide(shot []leaves.Block) (out put) {
	left, across := pageWide-r.amountsDeep(leftWide), 1
	if two := pageWide - r.amountsTwice(leftWide); left < 0 && two > left { // more than one column of them holds
		left, across = two, 2
	}
	out.free = pageWide - barDeep - r.noteDeep(columnWide)
	for _, w := range r.warned {
		if deep := warnDeep(w, leftWide); deep <= left {
			out.left, left = append(out.left, w), left-deep
			continue
		}
		out.over = append(out.over, w)
		out.free -= warnDeep(w, columnWide)
	}
	out.left = append(out.left, r.amounts(across)...)
	facts := []leaves.Block{leaves.Facts{Rows: r.facts}}
	if deep := r.factsDeep(leftWide); deep <= left || len(out.left) == 0 {
		out.left, left = append(out.left, facts...), left-deep
	} else {
		out.under = facts
		out.free -= r.factsDeep(columnWide)
	}
	if len(shot) == 0 {
		return out
	}
	if shotDeep <= left {
		out.left = append(out.left, shot...)
		return out
	}
	out.under = append(out.under, shot...)
	out.free -= shotDeep
	return out
}

// tall puts the page together in portrait: what is over the How and under it.
func (r recipe) tall(shot []leaves.Block) (out put) {
	out.free = pageTall - barDeep - r.noteDeep(tallWide)
	for _, w := range r.warned {
		out.over = append(out.over, w)
		out.free -= warnDeep(w, tallWide)
	}
	if !r.first {
		return out
	}
	out.under = []leaves.Block{leaves.Facts{Rows: r.facts}}
	out.free -= r.factsDeep(tallWide)
	switch {
	case len(shot) > 0 && len(r.Amounts) > 0 && len(r.Amounts) <= recipesInTwo:
		out.over = append(out.over, leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: shot}, {Share: 1, Blocks: r.amounts(1)}}})
		out.free -= math.Max(shotDeep, r.amountsDeep(besideWide)) + apart
		return out
	case len(r.Amounts) > recipesInTwo:
		out.over = append(out.over, r.amounts(2)...)
		out.free -= r.amountsDeep(besideWide)/2 + barDeep
	default:
		out.over = append(out.over, r.amounts(1)...)
		out.free -= r.amountsDeep(tallWide)
	}
	if len(shot) > 0 {
		out.under = append(out.under, shot...)
		out.free -= shotDeep
	}
	return out
}

func (r recipe) amounts(across int) []leaves.Block {
	if len(r.Amounts) == 0 || r.over {
		return nil
	}
	goes := make([]leaves.Item, len(r.Amounts))
	for i, a := range r.Amounts {
		if name, is := almanac.Heading(a); is {
			a = name + ":"
		}
		goes[i] = leaves.Item{Name: a}
	}
	return []leaves.Block{leaves.Bar{Title: "What goes in"}, leaves.Items{Rows: goes, Low: recipeLow, Across: across, Lines: recipeRows}}
}

func (r recipe) noteDeep(wide float64) float64 {
	deep := apart
	for _, n := range r.notes() {
		deep += apart + lines(n, wide, noteLetter, noteDeep)
	}
	return deep
}

// notes are what stands under its words.
func (r recipe) notes() (out []string) {
	if r.Old {
		out = append(out, AsHistory)
	}
	return append(out, r.asides...)
}

// how is the words of a page.
func (r sheet) how() (out []leaves.Block) {
	if r.to == r.from {
		return nil
	}
	if len(r.Steps) > 0 {
		out = []leaves.Block{leaves.Bar{Title: "How"}, leaves.Steps{Steps: r.Steps[r.from:r.to], First: almanac.Numbered(r.Steps[:r.from]) + 1}}
	} else {
		out = []leaves.Block{leaves.Bar{Title: "As it was printed"}, leaves.Say{Words: r.says[r.from:r.to], Whole: true}}
	}
	for _, n := range r.notes() {
		out = append(out, leaves.Note{Words: n})
	}
	return out
}

// fits says whether some of its words go on one page in both layouts.
func (r recipe) fits(from, to int, shot []leaves.Block) bool {
	wide, tall := 0.0, 0.0
	for _, s := range r.says[from:to] {
		wide += lines(s, columnWide, letter, lineDeep) + stepApart
		tall += lines(s, tallWide, letter, lineDeep) + stepApart
	}
	return wide <= r.wide(shot).free && tall <= r.tall(shot).free
}

// sheet is a page of a recipe: what of it stands there, from which of its words to which.
type sheet struct {
	recipe
	from, to int
	shot     []leaves.Block
}

// sheets are its pages: each has a word at the least, unless what goes in and the warnings leave no room
// for one of them; then they have a page to themselves and what goes in is not told again. The photograph is
// on the first page, if that has room for it. No page ends with a heading.
func (r recipe) sheets() (out []sheet) {
	r.first = true
	if len(r.Amounts) > 0 && !r.eachFits() {
		out = append(out, r.sheet(0, 0))
		r.first, r.over = false, true
	}
	for from := 0; from < len(r.says); r.first = false {
		one := r.sheet(from, from+1)
		for one.to < len(r.says) && r.fits(from, one.to+1, one.shot) {
			one.to++
		}
		if _, is := almanac.Heading(r.says[one.to-1]); is && one.to < len(r.says) && one.to > from+1 {
			one.to--
		}
		out, from = append(out, one), one.to
	}
	return out
}

// eachFits says whether each of its words has room beside what goes in.
func (r recipe) eachFits() bool {
	for i := range r.says {
		if !r.fits(i, i+1, nil) {
			return false
		}
	}
	return true
}

// sheet is the page with those words and with the photograph if it is the first and has room.
func (r recipe) sheet(from, to int) sheet {
	out := sheet{recipe: r, from: from, to: to}
	if r.first && r.fits(from, to, r.shot) {
		out.shot = r.shot
	}
	return out
}

// Recipe is the page of one, from a part of its words on; false where there is none. foot are buttons of
// the app's own.
func (p Pages) Recipe(id string, from int, foot ...leaves.Button) (leaves.Leaf, bool) {
	one := p.Of.Recipes.One(id)
	if one == nil {
		return leaves.Leaf{}, false
	}
	pages := p.recipe(one).sheets()
	r := pages[leaves.PartOf(len(pages), 1, from).From]
	how, wide, tall := r.how(), r.wide(r.shot), r.tall(r.shot)
	if r.from == r.to && wide.free < 0 { // the facts have no room beside the warnings; the next pages have them
		wide.under = nil
	}
	var shown []string
	if len(r.shot) > 0 {
		shown = r.Photographs[:1]
	}
	out := leaves.Leaf{
		Title: r.Name, Kind: Sourced, Matter: matter(told.Ref(almanac.RecipeSort+"/"+id), r.Name), Middle: p.Homes[almanac.RecipeSort].Back,
		Credit:  joined(some("Recipe: "+r.From.Name+", "+r.From.Licence+".", p.Credit(nil, shown...)), " "),
		Wide:    []leaves.Column{{Share: 1, Blocks: wide.left}, {Share: recipeHowShare, Blocks: flat(wide.over, how, wide.under)}},
		Tall:    flat(tall.over, how, tall.under),
		Listing: leaves.Listing{Rows: len(pages), Wide: 1, Tall: 1},
	}
	if r.Of != "" {
		if room, has := p.Link(r.Of); has {
			out.Foot = append(out.Foot, leaves.Button{Label: room.Name, Act: leaves.To(room.Link)})
		}
	}
	out.Foot = append(out.Foot, foot...)
	return out, true
}
