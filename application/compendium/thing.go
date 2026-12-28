package compendium

import (
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
)

// The room a photograph has on the page of a thing.
const (
	shotLow, shotTall      = 420, 820
	secondLow              = 300
	wordsLarger            = 2
	pictureShare, toldWide = 1, 1.1
)

// Page is the page of a thing, with what the app adds to it.
type Page struct {
	Ref   told.Ref
	Thing *almanac.Thing
	// Title is over the page; the thing's name where it is empty.
	Title string
	// Facts stand before the thing's own. First stand over its words, such as a warning; More under them.
	Facts       [][2]string
	First, More []leaves.Block
	// See are ways on besides the thing's own.
	See []told.Ref
	// Beside are what the arrows go through, in their order; none has no arrows.
	Beside []told.Ref
	Foot   []leaves.Button
	// Credit stands after whose the words are.
	Credit string
	Kind   string
	// Shots are how many of its photographs show; 0 for two.
	Shots int
	// Back is the way back where it is not that of the sort's home.
	Back leaves.Button
}

const shotsShown = 2

// Leaf is the page as a leaf: its photographs beside what is told of it. A thing with none has its words
// beside its facts.
func (p Pages) Leaf(of Page) leaves.Leaf {
	t := of.Thing
	sort, _ := of.Ref.Of()
	shown := of.Shots
	if shown == 0 {
		shown = shotsShown
	}
	shots := t.Photographs[:min(shown, len(t.Photographs))]
	facts := of.Facts
	for _, f := range t.Facts {
		facts = append(facts, [2]string{f.Name, f.Value})
	}
	name := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under}}
	var says, about, asides []leaves.Block
	if len(facts) > 0 {
		about = []leaves.Block{leaves.Facts{Rows: facts}}
	}
	if s := t.Says(); len(s) > 0 {
		says = []leaves.Block{leaves.Say{Words: s, Plus: wordsLarger}}
	}
	if len(t.Asides) > 0 {
		var parts [][2]string
		for _, a := range t.Asides {
			parts = append(parts, [2]string{a.Label, joined(a.Words.Sentences, " ")})
		}
		asides = []leaves.Block{leaves.Told{Parts: parts}}
	}
	see := p.See("See also", unique(t.See, of.See)...)
	words := t.Words
	for _, a := range t.Asides {
		words = append(words[:len(words):len(words)], a.Words)
	}
	if len(words) == 0 {
		for _, f := range t.Facts {
			if f.From.Name != "" {
				words = append(words, cited.Words{From: f.From})
			}
		}
	}
	out := leaves.Leaf{
		Title: of.Title, Kind: of.Kind, Credit: joined(some(p.Credit(words, shots...), of.Credit), " "),
		Called: t.Name, Article: t.Article(), Matter: matter(of.Ref, t.Name), Middle: of.Back, Foot: of.Foot,
	}
	if out.Title == "" {
		out.Title = t.Name
	}
	if out.Kind == "" {
		out.Kind = Sourced
	}
	if out.Middle.Label == "" {
		out.Middle = p.Homes[sort].Back
	}
	if out.Article != "" {
		out.Foot = append(out.Foot[:len(out.Foot):len(out.Foot)], leaves.Button{Label: ReadAbout, Act: leaves.Read()})
	}
	if len(of.Beside) > 1 {
		out.Arrows = true
		out.Before, out.After = p.beside(of.Beside, of.Ref)
	}
	rest := flat(asides, of.More, see)
	if len(shots) == 0 {
		out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, about, of.First, see)}, {Share: toldWide, Blocks: flat(says, asides, of.More)}}
		if len(says)+len(asides)+len(of.More) == 0 {
			out.Wide = out.Wide[:1]
		}
		out.Tall = flat(name, about, of.First, says, rest)
		return out
	}
	pictures, beside := p.Shot(shots[0], shotLow, 0, 1), p.Shot(shots[0], shotLow, shotTall, 1)
	for _, s := range shots[1:] {
		pictures = append(pictures, p.Shot(s, secondLow, 0, 1)...)
	}
	if len(shots) > 1 {
		split := leaves.Split{Weight: 1}
		for _, s := range shots {
			split.Parts = append(split.Parts, leaves.Column{Share: 1, Blocks: p.Shot(s, shotLow, 0, 1)})
		}
		beside = []leaves.Block{split}
	}
	out.Wide = []leaves.Column{{Share: pictureShare, Blocks: pictures}, {Share: toldWide, Blocks: flat(name, about, of.First, says, rest)}}
	out.Tall = flat(beside, name, about, of.First, says, rest)
	return out
}

// beside are the pages before and after one of a list; nothing at its ends.
func (p Pages) beside(all []told.Ref, one told.Ref) (before, after leaves.Act) {
	for i, r := range all {
		if r != one {
			continue
		}
		if i > 0 {
			before = p.Act(all[i-1])
		}
		if i < len(all)-1 {
			after = p.Act(all[i+1])
		}
	}
	return before, after
}

// Refs are the things of a list as Refs of their sort.
func Refs(sort string, all []*almanac.Thing) (out []told.Ref) {
	for _, t := range all {
		out = append(out, told.Ref(sort+"/"+t.ID))
	}
	return out
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, some := range of {
		out = append(out, some...)
	}
	return out
}

func some(of ...string) (out []string) {
	for _, s := range of {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func unique(of ...[]told.Ref) (out []told.Ref) {
	seen := map[told.Ref]bool{}
	for _, all := range of {
		for _, r := range all {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out
}
